package profile

import (
	"runtime"
	"testing"
)

func testProfile(name, path string, created int64, lastEdited int64, rules ...string) *Profile {
	p := &Profile{
		Name:    name,
		Source:  SourceLocal,
		Created: created,
		Fingerprints: []Fingerprint{{
			Type:      FingerprintTypePathID,
			Operation: FingerprintOperationEqualsID,
			Value:     path,
		}},
	}
	if len(rules) > 0 {
		p.Config = map[string]interface{}{
			"filter": map[string]interface{}{
				"endpoints": []string(rules),
			},
		}
	}
	p.LastEdited = lastEdited
	return p
}

func TestPickPrimaryProfilePrefersRules(t *testing.T) {
	withRules := testProfile("With Rules", `C:\App\Tool.exe`, 200, 0, "- .example.com.")
	older := testProfile("Older", `C:\App\tool.exe`, 100, 0)

	primary, secondaries := pickPrimaryProfile([]*Profile{older, withRules})
	if primary != withRules {
		t.Fatalf("expected profile with rules to be primary, got %q", primary.Name)
	}
	if len(secondaries) != 1 || secondaries[0] != older {
		t.Fatalf("expected the other profile to be secondary")
	}
}

func TestPickPrimaryProfilePrefersEdited(t *testing.T) {
	edited := testProfile("Edited", `C:\App\Tool.exe`, 200, 1700000000)
	older := testProfile("Older", `C:\App\tool.exe`, 100, 0)

	primary, _ := pickPrimaryProfile([]*Profile{older, edited})
	if primary != edited {
		t.Fatalf("expected edited profile to be primary, got %q", primary.Name)
	}
}

func TestPickPrimaryProfilePrefersOldest(t *testing.T) {
	older := testProfile("Older", `C:\App\Tool.exe`, 100, 0)
	newer := testProfile("Newer", `C:\App\tool.exe`, 200, 0)

	primary, _ := pickPrimaryProfile([]*Profile{newer, older})
	if primary != older {
		t.Fatalf("expected oldest profile to be primary, got %q", primary.Name)
	}
}

func TestMergeEndpointRules(t *testing.T) {
	primary := testProfile("Primary", `C:\App\Tool.exe`, 100, 0, "+ .keep.com.")
	secondary := testProfile("Secondary", `C:\App\tool.exe`, 200, 0,
		"+ .keep.com.", "+ .add.com.", "- .block.com.")

	mergeProfileConfig(primary, secondary)

	got := readRuleList(primary.Config, cfgKeyEndpoints)
	want := []string{"+ .keep.com.", "+ .add.com.", "- .block.com."}
	if len(got) != len(want) {
		t.Fatalf("expected %d rules, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rule %d: expected %q, got %q", i, want[i], got[i])
		}
	}
}

func TestMergeEndpointRulesIntoEmptyPrimary(t *testing.T) {
	primary := testProfile("Primary", `C:\App\Tool.exe`, 100, 0)
	secondary := testProfile("Secondary", `C:\App\tool.exe`, 200, 0, "+ .add.com.")

	mergeProfileConfig(primary, secondary)

	got := readRuleList(primary.Config, cfgKeyEndpoints)
	if len(got) != 1 || got[0] != "+ .add.com." {
		t.Fatalf("expected the secondary rule to be added, got %v", got)
	}
}

func TestReadRuleListFromJSON(t *testing.T) {
	// Values decoded from the database are []interface{}, not []string.
	cfg := map[string]interface{}{
		"filter": map[string]interface{}{
			"endpoints": []interface{}{"+ .a.com.", "- .b.com."},
		},
	}

	got := readRuleList(cfg, cfgKeyEndpoints)
	if len(got) != 2 || got[0] != "+ .a.com." || got[1] != "- .b.com." {
		t.Fatalf("expected two rules from JSON config, got %v", got)
	}
}

func TestMergeServiceEndpoints(t *testing.T) {
	primary := testProfile("Primary", `C:\App\Tool.exe`, 100, 0)
	secondary := testProfile("Secondary", `C:\App\tool.exe`, 200, 0)
	secondary.Config = map[string]interface{}{
		"filter": map[string]interface{}{
			"serviceEndpoints": []string{"+ LAN"},
		},
	}

	mergeProfileConfig(primary, secondary)

	got := readRuleList(primary.Config, cfgKeyServiceEndpoints)
	if len(got) != 1 || got[0] != "+ LAN" {
		t.Fatalf("expected the service endpoint rule to be added, got %v", got)
	}
}

func TestMergeDefaultActionInherited(t *testing.T) {
	primary := testProfile("Primary", `C:\App\Tool.exe`, 100, 0, "+ .add.com.")
	secondary := testProfile("Secondary", `C:\App\tool.exe`, 200, 0)
	secondary.Config = map[string]interface{}{
		"filter": map[string]interface{}{
			"defaultAction": "permit",
		},
	}

	mergeProfileConfig(primary, secondary)

	got := readFilterValue(primary.Config, cfgKeyDefaultAction)
	if got != "permit" {
		t.Fatalf("expected defaultAction to be inherited, got %v", got)
	}
}

func TestMergeDefaultActionKept(t *testing.T) {
	primary := testProfile("Primary", `C:\App\Tool.exe`, 100, 0, "+ .add.com.")
	primary.Config["filter"].(map[string]interface{})["defaultAction"] = "block"

	secondary := testProfile("Secondary", `C:\App\tool.exe`, 200, 0)
	secondary.Config = map[string]interface{}{
		"filter": map[string]interface{}{
			"defaultAction": "permit",
		},
	}

	mergeProfileConfig(primary, secondary)

	got := readFilterValue(primary.Config, cfgKeyDefaultAction)
	if got != "block" {
		t.Fatalf("expected primary defaultAction to be kept, got %v", got)
	}
}

func TestFoldsPathCaseOnlyOnWindows(t *testing.T) {
	pathFP := Fingerprint{Type: FingerprintTypePathID, Value: `C:\App\Tool.exe`}
	cmdlineFP := Fingerprint{Type: FingerprintTypeCmdlineID, Value: `C:\App\Tool.exe`}

	if got, want := foldsPathCase(pathFP), runtime.GOOS == "windows"; got != want {
		t.Fatalf("path fingerprint fold: got %v, want %v", got, want)
	}
	if foldsPathCase(cmdlineFP) {
		t.Fatal("command line fingerprints must stay case-sensitive")
	}
}

func TestPathFingerprintMatch(t *testing.T) {
	fp := Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationEqualsID,
		Value:     `C:\App\Tool.exe`,
	}

	equals := fingerprintEquals{Fingerprint: fp, fold: foldsPathCase(fp)}
	if equals.Match(`C:\App\Tool.exe`) == 0 {
		t.Fatal("exact path must match")
	}

	caseVariant := equals.Match(`C:\App\tool.exe`) > 0
	if runtime.GOOS == "windows" && !caseVariant {
		t.Fatal("case variant must match on windows")
	}
	if runtime.GOOS != "windows" && caseVariant {
		t.Fatal("case variant must not match outside windows")
	}

	prefix := fingerprintPrefix{
		Fingerprint: Fingerprint{
			Type:      FingerprintTypePathID,
			Operation: FingerprintOperationPrefixID,
			Value:     `C:\App\`,
		},
		fold:        true,
		foldedValue: `c:\app\`,
	}
	if prefix.Match(`C:\APP\Tool.exe`) == 0 {
		t.Fatal("prefix must match case-insensitively when folded")
	}
}
