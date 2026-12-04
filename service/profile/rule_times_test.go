package profile

import (
	"encoding/json"
	"testing"
)

func testRuleTimesProfile(rules map[string][]string, times map[string]int64) *Profile {
	profile := &Profile{Config: map[string]interface{}{}}
	filter := make(map[string]interface{})
	for configKey, list := range rules {
		filter[filterKey(configKey)] = list
	}
	if times != nil {
		raw, err := json.Marshal(times)
		if err != nil {
			panic(err)
		}
		filter[filterKey(CfgOptionRuleEditTimesKey)] = string(raw)
	}
	profile.Config["filter"] = filter
	return profile
}

func TestRuleEditTimeKey(t *testing.T) {
	cases := []struct {
		configKey string
		rule      string
		want      string
	}{
		{CfgOptionEndpointsKey, "- 74.144.159.197", "filter/endpoints|-|74.144.159.197"},
		{CfgOptionEndpointsKey, "+ .example.com.", "filter/endpoints|+|.example.com."},
		{CfgOptionEndpointsKey, "-  .example.com.  # note", "filter/endpoints|-|.example.com."},
		{CfgOptionServiceEndpointsKey, "+ * tcp/22", "filter/serviceEndpoints|+|* tcp/22"},
		{CfgOptionEndpointsKey, "-1.1.1.1", ""},
		{CfgOptionEndpointsKey, "", ""},
	}

	for _, testCase := range cases {
		got, ok := ruleEditTimeKey(testCase.configKey, testCase.rule)
		if testCase.want == "" {
			if ok {
				t.Fatalf("rule %q: expected no key, got %q", testCase.rule, got)
			}
			continue
		}
		if !ok || got != testCase.want {
			t.Fatalf("rule %q: expected %q, got %q (ok=%v)", testCase.rule, testCase.want, got, ok)
		}
	}
}

func TestStampRuleEditTimesFreezesSiblings(t *testing.T) {
	previous := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 1.1.1.1", "- 2.2.2.2"},
	}, nil)
	updated := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 3.3.3.3", "- 1.1.1.1", "- 2.2.2.2"},
	}, nil)

	stampRuleEditTimes(updated, previous, 100, 200)

	times := readRuleEditTimes(updated.Config)
	if len(times) != 3 {
		t.Fatalf("expected 3 timestamps, got %d: %v", len(times), times)
	}
	if times["filter/endpoints|-|1.1.1.1"] != 100 {
		t.Fatalf("existing rule must keep the previous profile time, got %v", times)
	}
	if times["filter/endpoints|-|2.2.2.2"] != 100 {
		t.Fatalf("existing rule must keep the previous profile time, got %v", times)
	}
	if times["filter/endpoints|-|3.3.3.3"] != 200 {
		t.Fatalf("new rule must get the current time, got %v", times)
	}
}

func TestStampRuleEditTimesKeepsExplicitStamps(t *testing.T) {
	previous := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 1.1.1.1", "- 2.2.2.2"},
	}, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 50,
	})
	updated := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 3.3.3.3", "- 1.1.1.1", "- 2.2.2.2"},
	}, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 50,
		"filter/endpoints|-|3.3.3.3": 150,
	})

	stampRuleEditTimes(updated, previous, 100, 200)

	times := readRuleEditTimes(updated.Config)
	if times["filter/endpoints|-|1.1.1.1"] != 50 {
		t.Fatalf("existing stamp must be kept, got %v", times)
	}
	if times["filter/endpoints|-|2.2.2.2"] != 100 {
		t.Fatalf("existing unstamped rule must be frozen, got %v", times)
	}
	if times["filter/endpoints|-|3.3.3.3"] != 150 {
		t.Fatalf("explicit stamp of a new rule must be kept, got %v", times)
	}
}

func TestStampRuleEditTimesDropsRemovedRules(t *testing.T) {
	previous := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 1.1.1.1", "- 2.2.2.2"},
	}, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 50,
		"filter/endpoints|-|2.2.2.2": 60,
	})
	updated := testRuleTimesProfile(map[string][]string{
		CfgOptionEndpointsKey: {"- 1.1.1.1"},
	}, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 50,
		"filter/endpoints|-|2.2.2.2": 60,
	})

	stampRuleEditTimes(updated, previous, 100, 200)

	times := readRuleEditTimes(updated.Config)
	if len(times) != 1 || times["filter/endpoints|-|1.1.1.1"] != 50 {
		t.Fatalf("removed rule must drop its timestamp, got %v", times)
	}
}

func TestStampRuleEditTimesServiceEndpoints(t *testing.T) {
	previous := testRuleTimesProfile(map[string][]string{
		CfgOptionServiceEndpointsKey: {"+ LAN"},
	}, nil)
	updated := testRuleTimesProfile(map[string][]string{
		CfgOptionServiceEndpointsKey: {"- LAN", "+ LAN"},
	}, nil)

	stampRuleEditTimes(updated, previous, 100, 200)

	times := readRuleEditTimes(updated.Config)
	if times["filter/serviceEndpoints|+|LAN"] != 100 {
		t.Fatalf("existing service rule must be frozen, got %v", times)
	}
	if times["filter/serviceEndpoints|-|LAN"] != 200 {
		t.Fatalf("new service rule must get the current time, got %v", times)
	}
}

func TestStampRuleEditTimesNoRules(t *testing.T) {
	withoutTimes := testRuleTimesProfile(nil, nil)
	stampRuleEditTimes(withoutTimes, nil, 0, 200)
	if readFilterValue(withoutTimes.Config, CfgOptionRuleEditTimesKey) != nil {
		t.Fatal("must not add a timestamp map to a profile without rules")
	}

	withTimes := testRuleTimesProfile(nil, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 50,
	})
	stampRuleEditTimes(withTimes, nil, 0, 200)
	if times := readRuleEditTimes(withTimes.Config); len(times) != 0 {
		t.Fatalf("stale timestamps must be cleared, got %v", times)
	}
}
