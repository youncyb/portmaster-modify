package profile

import (
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const (
	versionPlaceholder = "<pm-version>"
	buildPlaceholder   = "<pm-build>"
)

var (
	semanticVersionRe   = regexp.MustCompile(`\d+(?:\.\d+){1,3}`)
	fullBuildHashRe     = regexp.MustCompile(`^[0-9a-fA-F]{8,}$`)
	embeddedBuildHashRe = regexp.MustCompile(`(?:^|[_-])([0-9a-fA-F]{8,})(?:$|[_-])`)
	numericBuildRe      = regexp.MustCompile(`^\d{5,}$`)
)

// versionPathTemplate replaces version-like path segments with placeholders.
// The binary name (the last segment) is never replaced, so different
// executables cannot end up in the same template.
func versionPathTemplate(path string) (template string, versioned bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return path, false
	}

	separator := `\`
	if !strings.Contains(path, `\`) && strings.Contains(path, "/") {
		separator = "/"
	}

	segments := strings.Split(path, separator)
	if len(segments) < 2 {
		return path, false
	}

	for i := 0; i < len(segments)-1; i++ {
		// A literal "*" directory is a manual wildcard for a version segment.
		if segments[i] == "*" {
			segments[i] = versionPlaceholder
			versioned = true
			continue
		}

		normalized, changed := normalizeVersionSegment(segments[i])
		if changed {
			segments[i] = normalized
			versioned = true
		}
	}

	return strings.Join(segments, separator), versioned
}

func normalizeVersionSegment(segment string) (string, bool) {
	if segment == "" {
		return segment, false
	}

	if isBuildHash(segment) || numericBuildRe.MatchString(segment) {
		return buildPlaceholder, true
	}

	normalized := segment
	changed := false

	if replaced, ok := replaceEmbeddedBuildHash(normalized); ok {
		normalized = replaced
		changed = true
	}

	if semanticVersionRe.MatchString(normalized) {
		normalized = semanticVersionRe.ReplaceAllString(normalized, versionPlaceholder)
		changed = true
	}

	return normalized, changed
}

func isBuildHash(segment string) bool {
	if !fullBuildHashRe.MatchString(segment) {
		return false
	}
	return hasLetter(segment) && hasDigit(segment)
}

func replaceEmbeddedBuildHash(segment string) (string, bool) {
	matches := embeddedBuildHashRe.FindAllStringSubmatchIndex(segment, -1)
	if len(matches) == 0 {
		return segment, false
	}

	var builder strings.Builder
	last := 0
	changed := false
	for _, match := range matches {
		hash := segment[match[2]:match[3]]
		if !hasLetter(hash) || !hasDigit(hash) {
			continue
		}
		builder.WriteString(segment[last:match[2]])
		builder.WriteString(buildPlaceholder)
		last = match[3]
		changed = true
	}
	if !changed {
		return segment, false
	}
	builder.WriteString(segment[last:])
	return builder.String(), true
}

func hasLetter(value string) bool {
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

func hasDigit(value string) bool {
	for _, r := range value {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

// versionTemplateRegex turns a path template into an anchored, case-insensitive
// path fingerprint regex.
func versionTemplateRegex(template string) (string, bool) {
	if !strings.Contains(template, versionPlaceholder) && !strings.Contains(template, buildPlaceholder) {
		return "", false
	}

	separator := `\`
	segmentPattern := `[^\\]+`
	if !strings.Contains(template, `\`) && strings.Contains(template, "/") {
		separator = "/"
		segmentPattern = `[^/]+`
	}

	sentinel := "\x00"
	replacer := strings.NewReplacer(versionPlaceholder, sentinel, buildPlaceholder, sentinel)
	parts := strings.Split(replacer.Replace(template), sentinel)

	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		quoted = append(quoted, regexp.QuoteMeta(part))
	}

	expression := "^" + strings.Join(quoted, segmentPattern) + "$"
	if separator == `\` && runtime.GOOS == "windows" {
		expression = "(?i)" + expression
	}

	if _, err := regexp.Compile(expression); err != nil {
		return "", false
	}
	return expression, true
}

// newPathFingerprints returns the exact path fingerprint and, for versioned
// paths, an additional template regex that matches future versions.
func newPathFingerprints(path string) []Fingerprint {
	fingerprints := []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationEqualsID,
		Value:     path,
	}}

	if template, versioned := versionPathTemplate(path); versioned {
		if expression, ok := versionTemplateRegex(template); ok {
			fingerprints = append(fingerprints, Fingerprint{
				Type:      FingerprintTypePathID,
				Operation: FingerprintOperationRegexID,
				Value:     expression,
			})
		}
	}

	return fingerprints
}

// pathTemplateGroup collects profiles whose only matching data is one or more
// path equals fingerprints sharing the same version template.
type pathTemplateGroup struct {
	template  string
	versioned bool
	hasPrefix bool
	profiles  []*Profile
	variants  map[string]struct{}
}

func (group *pathTemplateGroup) hasVersionVariants() bool {
	return group.versioned && (len(group.variants) > 1 || group.hasPrefix)
}

func templateGroupKey(template string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(template)
	}
	return template
}

// profilePathTemplate returns the shared path template of a profile. It only
// accepts profiles whose fingerprints are exclusively path equals entries;
// profiles with tag, cmdline, env or regex fingerprints are left alone.
func profilePathTemplate(p *Profile) (template string, versioned bool, ok bool) {
	if p == nil || p.Internal || len(p.Fingerprints) == 0 {
		return "", false, false
	}

	var (
		paths     []string
		regexFPs  []string
		prefixFPs []string
	)
	for _, fp := range p.Fingerprints {
		if fp.Type != FingerprintTypePathID {
			return "", false, false
		}
		switch fp.Operation {
		case FingerprintOperationEqualsID:
			if strings.TrimSpace(fp.Value) == "" {
				return "", false, false
			}
			paths = append(paths, fp.Value)
		case FingerprintOperationRegexID:
			regexFPs = append(regexFPs, fp.Value)
		case FingerprintOperationPrefixID:
			prefix := strings.TrimSpace(fp.Value)
			if prefix == "" {
				return "", false, false
			}
			prefixFPs = append(prefixFPs, prefix)
		default:
			return "", false, false
		}
	}
	if len(paths) == 0 {
		return "", false, false
	}

	for i, path := range paths {
		current, currentVersioned := versionPathTemplate(path)
		if i == 0 {
			template = current
			versioned = currentVersioned
			continue
		}
		if templateGroupKey(template) != templateGroupKey(current) {
			return "", false, false
		}
		if currentVersioned {
			versioned = true
		}
	}

	// A prefix fingerprint is only acceptable when it is the version parent
	// directory of the template.
	for _, prefix := range prefixFPs {
		if !isVersionChildTemplate(template, prefix) {
			return "", false, false
		}
	}

	// Profiles may already carry the version template regex from a previous
	// merge. Accept it only when it is anchored and covers all exact paths.
	for _, expression := range regexFPs {
		if !pathRegexCoversPaths(expression, paths) {
			return "", false, false
		}
	}

	return template, versioned, true
}

func pathRegexCoversPaths(expression string, paths []string) bool {
	trimmed := expression
	if strings.HasPrefix(trimmed, "(?i)") {
		trimmed = strings.TrimPrefix(trimmed, "(?i)")
	}
	if !strings.HasPrefix(trimmed, "^") || !strings.HasSuffix(trimmed, "$") {
		return false
	}

	regex, err := regexp.Compile(expression)
	if err != nil {
		return false
	}
	for _, path := range paths {
		if !regex.MatchString(path) {
			return false
		}
	}
	return true
}

func groupProfilesByPathTemplate(profiles []*Profile) []*pathTemplateGroup {
	groups := make(map[string]*pathTemplateGroup)
	for _, p := range profiles {
		template, versioned, ok := profilePathTemplate(p)
		if !ok {
			continue
		}

		key := templateGroupKey(template)
		group := groups[key]
		if group == nil {
			group = &pathTemplateGroup{
				template:  template,
				versioned: versioned,
				variants:  make(map[string]struct{}),
			}
			groups[key] = group
		}
		group.profiles = append(group.profiles, p)
		if versioned {
			group.versioned = true
		}
		for _, fp := range p.Fingerprints {
			group.variants[templateGroupKey(fp.Value)] = struct{}{}
		}
	}

	out := make([]*pathTemplateGroup, 0, len(groups))
	for _, group := range groups {
		out = append(out, group)
	}
	sort.Slice(out, func(i, j int) bool {
		return templateGroupKey(out[i].template) < templateGroupKey(out[j].template)
	})

	attachVersionParentPrefixProfiles(out, profiles)
	return out
}

// profilePathPrefix returns the path prefix if the profile matches exactly one
// directory prefix.
func profilePathPrefix(p *Profile) (string, bool) {
	if p == nil || p.Internal || len(p.Fingerprints) != 1 {
		return "", false
	}

	fp := p.Fingerprints[0]
	if fp.Type != FingerprintTypePathID || fp.Operation != FingerprintOperationPrefixID {
		return "", false
	}

	prefix := strings.TrimSpace(fp.Value)
	if prefix == "" {
		return "", false
	}
	if !strings.HasSuffix(prefix, `\`) && !strings.HasSuffix(prefix, "/") {
		return "", false
	}
	return prefix, true
}

func pathBaseName(path string) string {
	path = strings.TrimRight(strings.TrimSpace(path), `\/`)
	if path == "" {
		return ""
	}
	if idx := strings.LastIndexAny(path, `\/`); idx >= 0 {
		return path[idx+1:]
	}
	return path
}

// isVersionChildTemplate reports whether the prefix is the immediate parent of
// the version directories in the template.
func isVersionChildTemplate(template, prefix string) bool {
	if len(template) <= len(prefix) {
		return false
	}

	if runtime.GOOS == "windows" {
		if !strings.EqualFold(template[:len(prefix)], prefix) {
			return false
		}
	} else if !strings.HasPrefix(template, prefix) {
		return false
	}

	separator := `\`
	if !strings.Contains(template, `\`) && strings.Contains(template, "/") {
		separator = "/"
	}

	remainder := template[len(prefix):]
	return strings.HasPrefix(remainder, versionPlaceholder+separator) ||
		strings.HasPrefix(remainder, buildPlaceholder+separator)
}

// attachVersionParentPrefixProfiles merges profiles that use a path prefix for
// the version parent directory (for example
// "...\EdgeWebView\Application\") into the version group. Keeping the prefix
// fingerprint means the merged profile still matches every version and now
// carries all rules from both profiles.
func attachVersionParentPrefixProfiles(groups []*pathTemplateGroup, profiles []*Profile) {
	for _, p := range profiles {
		prefix, ok := profilePathPrefix(p)
		if !ok {
			continue
		}

		var match *pathTemplateGroup
		ambiguous := false
		for _, group := range groups {
			if !group.versioned || !sameProfileIdentity(p, group) {
				continue
			}
			if !isVersionChildTemplate(group.template, prefix) {
				continue
			}
			if match != nil {
				ambiguous = true
				break
			}
			match = group
		}
		if match == nil || ambiguous {
			continue
		}

		alreadyAttached := false
		for _, existing := range match.profiles {
			if existing == p {
				alreadyAttached = true
				break
			}
		}
		if !alreadyAttached {
			match.profiles = append(match.profiles, p)
			match.hasPrefix = true
		}
	}
}

func sameProfileIdentity(prefixProfile *Profile, group *pathTemplateGroup) bool {
	if prefixProfile == nil || len(group.profiles) == 0 {
		return false
	}

	groupProfile := group.profiles[0]
	groupBase := pathBaseName(groupProfile.Fingerprints[0].Value)
	prefixBase := pathBaseName(prefixProfile.PresentationPath)
	if prefixBase == "" {
		prefixBase = pathBaseName(prefixProfile.LinkedPath)
	}
	if prefixBase != "" && groupBase != "" && strings.EqualFold(prefixBase, groupBase) {
		return true
	}

	return groupProfile.Name != "" &&
		strings.EqualFold(prefixProfile.Name, groupProfile.Name)
}

// addVersionTemplateFingerprint adds an anchored template regex to the
// surviving profile so that future versions match it without creating a new
// profile.
func addVersionTemplateFingerprint(primary *Profile, template string) bool {
	expression, ok := versionTemplateRegex(template)
	if !ok {
		return false
	}

	for _, fp := range primary.Fingerprints {
		if fp.Type != FingerprintTypePathID || fp.Operation != FingerprintOperationRegexID {
			continue
		}
		same := fp.Value == expression
		if runtime.GOOS == "windows" {
			same = strings.EqualFold(fp.Value, expression)
		}
		if same {
			return false
		}
	}

	primary.Fingerprints = append(primary.Fingerprints, Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationRegexID,
		Value:     expression,
	})
	return true
}

func preparePathTemplateMerge(group *pathTemplateGroup) (*Profile, []*Profile) {
	if group == nil || len(group.profiles) < 2 {
		return nil, nil
	}

	primary, secondaries := pickPrimaryProfile(group.profiles)
	if primary == nil || len(secondaries) == 0 {
		return nil, nil
	}

	for _, secondary := range secondaries {
		mergeProfileConfig(primary, secondary)
	}

	// If any profile in the group already carries the template regex, keep that
	// single copy when the merged profile is created.
	if group.hasVersionVariants() && !groupHasTemplateRegex(group) {
		addVersionTemplateFingerprint(primary, group.template)
	}

	return primary, secondaries
}

func groupHasTemplateRegex(group *pathTemplateGroup) bool {
	if group == nil {
		return false
	}
	expression, ok := versionTemplateRegex(group.template)
	if !ok {
		return false
	}

	for _, profile := range group.profiles {
		for _, fingerprint := range profile.Fingerprints {
			if fingerprint.Type != FingerprintTypePathID || fingerprint.Operation != FingerprintOperationRegexID {
				continue
			}
			same := fingerprint.Value == expression
			if runtime.GOOS == "windows" {
				same = strings.EqualFold(fingerprint.Value, expression)
			}
			if same {
				return true
			}
		}
	}
	return false
}

// deduplicatePathRegexFingerprints removes duplicate path regex fingerprints
// with the same value, keeping the first one.
func deduplicatePathRegexFingerprints(p *Profile) bool {
	if p == nil || len(p.Fingerprints) < 2 {
		return false
	}

	seen := make(map[string]struct{})
	filtered := make([]Fingerprint, 0, len(p.Fingerprints))
	changed := false
	for _, fingerprint := range p.Fingerprints {
		if fingerprint.Type == FingerprintTypePathID && fingerprint.Operation == FingerprintOperationRegexID {
			key := fingerprint.Value
			if runtime.GOOS == "windows" {
				key = strings.ToLower(key)
			}
			if _, ok := seen[key]; ok {
				changed = true
				continue
			}
			seen[key] = struct{}{}
		}
		filtered = append(filtered, fingerprint)
	}
	if changed {
		p.Fingerprints = filtered
	}
	return changed
}
