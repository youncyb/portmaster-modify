package profile

import (
	"fmt"
	"sort"
	"strings"

	"github.com/safing/portmaster/base/database/query"
	"github.com/safing/portmaster/base/log"
	"github.com/safing/portmaster/service/mgr"
)

// Path fingerprints are matched case-insensitively on Windows (see
// foldsPathCase). Profiles that were created before that change may still
// exist twice for the same executable, once per spelling. Matching would then
// return the same score for both and drop one of them when resolving a
// conflict, so the duplicates are merged on startup.

const (
	cfgKeyEndpoints        = "filter/endpoints"
	cfgKeyServiceEndpoints = "filter/serviceEndpoints"
	cfgKeyDefaultAction    = "filter/defaultAction"
)

// deduplicatePathProfiles merges local profiles that describe the same
// executable at the same path template. This covers both case-only path
// duplicates and versioned directories such as
// "...\EdgeWebView\Application\158.0.4370.61\msedgewebview2.exe".
func deduplicatePathProfiles(w *mgr.WorkerCtx) error {
	if err := cleanupDuplicatePathRegexFingerprints(); err != nil {
		log.Warningf("profile: failed to clean duplicate path regex fingerprints: %s", err)
	}

	groups, err := collectPathTemplateGroups()
	if err != nil {
		return err
	}

	merged := 0
	for _, group := range groups {
		primary, secondaries := preparePathTemplateMerge(group)
		if primary == nil || len(secondaries) == 0 {
			continue
		}

		_, err := MergeProfiles(primary.Name, primary, secondaries...)
		if err != nil {
			log.Warningf("profile: failed to merge duplicate profiles of %q: %s", primary.Name, err)
			continue
		}

		merged++
		if group.versioned {
			log.Infof("profile: merged %d versioned duplicate profile(s) of %q",
				len(secondaries), primary.Name)
		} else {
			log.Infof("profile: merged %d case-only duplicate profile(s) of %q",
				len(secondaries), primary.Name)
		}
	}

	if merged > 0 {
		log.Infof("profile: merged %d duplicate profile group(s)", merged)
	}

	return nil
}

// cleanupDuplicatePathRegexFingerprints removes duplicate path regex
// fingerprints that may have been produced by repeated merges.
func cleanupDuplicatePathRegexFingerprints() error {
	it, err := profileDB.Query(query.New(ProfilesDBPath + MakeScopedID(SourceLocal, "")))
	if err != nil {
		return fmt.Errorf("failed to query local profiles: %w", err)
	}

	var changedProfiles []*Profile
	for r := range it.Next {
		p, err := loadProfile(r)
		if err != nil {
			log.Debugf("profile: failed to load profile %s for regex cleanup: %s", r.Key(), err)
			continue
		}
		if deduplicatePathRegexFingerprints(p) {
			changedProfiles = append(changedProfiles, p)
		}
	}
	if err := it.Err(); err != nil {
		return fmt.Errorf("failed to iterate over local profiles: %w", err)
	}

	for _, p := range changedProfiles {
		if err := p.Save(); err != nil {
			log.Warningf("profile: failed to save profile %s after regex cleanup: %s", p.ScopedID(), err)
		}
	}
	if len(changedProfiles) > 0 {
		log.Infof("profile: removed duplicate path regex fingerprints from %d profile(s)",
			len(changedProfiles))
	}
	return nil
}

// collectPathTemplateGroups returns local profiles grouped by their normalized
// path template. Only profiles whose fingerprints are exclusively path equals
// entries are considered, so merging cannot change other matching behavior.
func collectPathTemplateGroups() ([]*pathTemplateGroup, error) {
	it, err := profileDB.Query(query.New(ProfilesDBPath + MakeScopedID(SourceLocal, "")))
	if err != nil {
		return nil, fmt.Errorf("failed to query local profiles: %w", err)
	}

	var profiles []*Profile
	for r := range it.Next {
		p, err := loadProfile(r)
		if err != nil {
			log.Debugf("profile: failed to load profile %s for deduplication: %s", r.Key(), err)
			continue
		}
		profiles = append(profiles, p)
	}

	if err := it.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over local profiles: %w", err)
	}

	return groupProfilesByPathTemplate(profiles), nil
}

// pickPrimaryProfile chooses the profile that should survive the merge.
// Profiles with custom endpoint rules win, then user-edited profiles, then
// the oldest one. The remaining profiles are returned as secondaries.
func pickPrimaryProfile(group []*Profile) (*Profile, []*Profile) {
	if len(group) == 0 {
		return nil, nil
	}

	sorted := make([]*Profile, len(group))
	copy(sorted, group)

	sort.SliceStable(sorted, func(i, j int) bool {
		iRules := countEndpointRules(sorted[i])
		jRules := countEndpointRules(sorted[j])
		if iRules != jRules {
			return iRules > jRules
		}

		iEdited := sorted[i].LastEdited > 0
		jEdited := sorted[j].LastEdited > 0
		if iEdited != jEdited {
			return iEdited
		}

		return sorted[i].Created < sorted[j].Created
	})

	return sorted[0], sorted[1:]
}

func countEndpointRules(p *Profile) int {
	return len(readRuleList(p.Config, cfgKeyEndpoints)) +
		len(readRuleList(p.Config, cfgKeyServiceEndpoints))
}

// mergeProfileConfig merges the settings that are safe to combine:
// endpoint rules are appended, and the default action is inherited only when
// the primary does not set one. Everything else keeps the primary's value.
func mergeProfileConfig(primary, secondary *Profile) {
	freezeRuleEditTimes(primary)
	freezeRuleEditTimes(secondary)

	for _, cfgKey := range []string{cfgKeyEndpoints, cfgKeyServiceEndpoints} {
		extra := readRuleList(secondary.Config, cfgKey)
		if len(extra) == 0 {
			continue
		}

		existing := readRuleList(primary.Config, cfgKey)
		seen := make(map[string]struct{}, len(existing))
		for _, rule := range existing {
			seen[rule] = struct{}{}
		}

		for _, rule := range extra {
			if _, ok := seen[rule]; ok {
				continue
			}
			existing = append(existing, rule)
			seen[rule] = struct{}{}
		}

		writeFilterValue(primary, cfgKey, existing)
	}

	// Keep per-rule edit timestamps from both profiles.
	primaryTimes := readRuleEditTimes(primary.Config)
	secondaryTimes := readRuleEditTimes(secondary.Config)
	timesChanged := false
	for key, value := range secondaryTimes {
		if primaryTimes[key] == 0 {
			primaryTimes[key] = value
			timesChanged = true
		}
	}
	if timesChanged {
		writeRuleEditTimes(primary, primaryTimes)
	}

	if readFilterValue(primary.Config, cfgKeyDefaultAction) == nil {
		if value := readFilterValue(secondary.Config, cfgKeyDefaultAction); value != nil {
			writeFilterValue(primary, cfgKeyDefaultAction, value)
		}
	}
}

// filterKey returns the option name inside the "filter" section.
func filterKey(cfgKey string) string {
	return cfgKey[strings.LastIndex(cfgKey, "/")+1:]
}

// readFilterValue returns the raw value of a key in the "filter" section.
func readFilterValue(cfg map[string]interface{}, cfgKey string) interface{} {
	filter, ok := cfg["filter"].(map[string]interface{})
	if !ok {
		return nil
	}

	return filter[filterKey(cfgKey)]
}

// readRuleList returns the rule list stored at "filter/endpoints" or
// "filter/serviceEndpoints".
func readRuleList(cfg map[string]interface{}, cfgKey string) []string {
	raw := readFilterValue(cfg, cfgKey)
	switch list := raw.(type) {
	case []string:
		return list
	case []interface{}:
		// Config values decoded from JSON are []interface{}.
		rules := make([]string, 0, len(list))
		for _, item := range list {
			if rule, ok := item.(string); ok {
				rules = append(rules, rule)
			}
		}
		return rules
	default:
		return nil
	}
}

func writeFilterValue(p *Profile, cfgKey string, value interface{}) {
	if p.Config == nil {
		p.Config = make(map[string]interface{})
	}

	filter, ok := p.Config["filter"].(map[string]interface{})
	if !ok {
		filter = make(map[string]interface{})
		p.Config["filter"] = filter
	}

	filter[filterKey(cfgKey)] = value
}
