package profile

import (
	"encoding/json"
	"strings"
	"unicode"
)

// ruleEditTimeKey mirrors the key format used by the dashboard recent-rules UI:
// <config key>|<+ or ->|<entity>.
func ruleEditTimeKey(configKey, rule string) (string, bool) {
	body := strings.TrimSpace(rule)
	if idx := strings.IndexByte(body, '#'); idx >= 0 {
		body = strings.TrimSpace(body[:idx])
	}
	if len(body) < 3 {
		return "", false
	}

	prefix := body[0]
	if prefix != '+' && prefix != '-' {
		return "", false
	}
	if !unicode.IsSpace(rune(body[1])) {
		return "", false
	}

	entity := strings.TrimSpace(body[1:])
	if entity == "" {
		return "", false
	}

	return configKey + "|" + string(prefix) + "|" + entity, true
}

func readRuleEditTimes(config map[string]interface{}) map[string]int64 {
	times := make(map[string]int64)

	raw, ok := readFilterValue(config, CfgOptionRuleEditTimesKey).(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return times
	}

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var stored map[string]json.Number
	if err := decoder.Decode(&stored); err != nil {
		return times
	}

	for key, number := range stored {
		if key == "" {
			continue
		}
		value, err := number.Int64()
		if err == nil && value > 0 {
			times[key] = value
		}
	}

	return times
}

func writeRuleEditTimes(profile *Profile, times map[string]int64) {
	if profile == nil {
		return
	}

	raw, err := json.Marshal(times)
	if err != nil {
		return
	}
	writeFilterValue(profile, CfgOptionRuleEditTimesKey, string(raw))
}

func collectRuleTimeKeys(config map[string]interface{}) map[string]struct{} {
	keys := make(map[string]struct{})
	for _, configKey := range []string{CfgOptionEndpointsKey, CfgOptionServiceEndpointsKey} {
		for _, rule := range readRuleList(config, configKey) {
			if key, ok := ruleEditTimeKey(configKey, rule); ok {
				keys[key] = struct{}{}
			}
		}
	}
	return keys
}

// freezeRuleEditTimes assigns the profile's current edit time to every rule
// that has no stamp yet. This preserves the time the recent-rules UI displayed
// before a profile merge rewrites the profile modified time.
func freezeRuleEditTimes(profile *Profile) {
	if profile == nil || profile.Config == nil {
		return
	}

	previousTime := profileEditTime(profile)
	if previousTime <= 0 {
		return
	}

	times := readRuleEditTimes(profile.Config)
	changed := false
	for _, configKey := range []string{CfgOptionEndpointsKey, CfgOptionServiceEndpointsKey} {
		for _, rule := range readRuleList(profile.Config, configKey) {
			key, ok := ruleEditTimeKey(configKey, rule)
			if !ok {
				continue
			}
			if times[key] == 0 {
				times[key] = previousTime
				changed = true
			}
		}
	}
	if changed {
		writeRuleEditTimes(profile, times)
	}
}

// stampRuleEditTimes keeps the per-rule edit times independent from the profile
// modified time. Rules that already carry a stamp keep it. Rules that existed
// before but have no stamp are frozen at the previous profile time, so only
// actually added or edited rules move to "now".
func stampRuleEditTimes(profile, previous *Profile, previousTime, now int64) {
	if profile == nil || profile.Config == nil {
		return
	}

	active := collectRuleTimeKeys(profile.Config)
	times := readRuleEditTimes(profile.Config)
	if len(active) == 0 {
		if len(times) > 0 {
			writeRuleEditTimes(profile, map[string]int64{})
		}
		return
	}

	previousActive := make(map[string]struct{})
	previousTimes := make(map[string]int64)
	if previous != nil {
		previousActive = collectRuleTimeKeys(previous.Config)
		previousTimes = readRuleEditTimes(previous.Config)
	}

	for key := range active {
		if times[key] > 0 {
			continue
		}
		if previousTimes[key] > 0 {
			times[key] = previousTimes[key]
			continue
		}
		if _, existed := previousActive[key]; existed {
			if previousTime > 0 {
				times[key] = previousTime
			}
			continue
		}
		times[key] = now
	}

	for key := range times {
		if _, ok := active[key]; !ok {
			delete(times, key)
		}
	}

	writeRuleEditTimes(profile, times)
}

// profileEditTime returns the timestamp the recent-rules UI would show for a
// rule that has no per-rule stamp yet.
func profileEditTime(profile *Profile) int64 {
	if profile == nil {
		return 0
	}
	if meta := profile.Meta(); meta != nil {
		if meta.Modified > 0 {
			return meta.Modified
		}
		if meta.Created > 0 {
			return meta.Created
		}
	}
	if profile.LastEdited > 0 {
		return profile.LastEdited
	}
	return profile.Created
}
