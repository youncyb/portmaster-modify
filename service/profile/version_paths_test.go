package profile

import (
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const (
	edgePath158 = `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\158.0.4370.61\msedgewebview2.exe`
	edgePath153 = `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\153.0.4234.48\msedgewebview2.exe`
	edgePathNew = `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\160.0.0000.0\msedgewebview2.exe`

	llamaPath286 = `C:\Users\younc\.lmstudio\extensions\backends\llama.cpp-win-x86_64-nvidia-cuda12-avx2-2.86.0\llama-server.exe`
	llamaPath227 = `C:\Users\younc\.lmstudio\extensions\backends\llama.cpp-win-x86_64-nvidia-cuda12-avx2-2.27.1\llama-server.exe`

	edgeTemplate = `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\<pm-version>\msedgewebview2.exe`
)

func TestVersionPathTemplate(t *testing.T) {
	cases := []struct {
		name          string
		path          string
		wantTemplate  string
		wantVersioned bool
	}{
		{
			name:          "edge",
			path:          edgePath158,
			wantTemplate:  edgeTemplate,
			wantVersioned: true,
		},
		{
			name:          "llama",
			path:          llamaPath286,
			wantTemplate:  `C:\Users\younc\.lmstudio\extensions\backends\llama.cpp-win-x86_64-nvidia-cuda12-avx2-<pm-version>\llama-server.exe`,
			wantVersioned: true,
		},
		{
			name:          "google updater",
			path:          `C:\Program Files (x86)\Google\GoogleUpdater\159.0.8140.0\updater.exe`,
			wantTemplate:  `C:\Program Files (x86)\Google\GoogleUpdater\<pm-version>\updater.exe`,
			wantVersioned: true,
		},
		{
			name:          "vs code build hash",
			path:          `D:\app\Microsoft VS Code\645f29cc31\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`,
			wantTemplate:  `D:\app\Microsoft VS Code\<pm-build>\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`,
			wantVersioned: true,
		},
		{
			name:          "codex build hash",
			path:          `C:\Users\younc\AppData\Local\OpenAI\Codex\bin\bffc5354119c8421\codex.exe`,
			wantTemplate:  `C:\Users\younc\AppData\Local\OpenAI\Codex\bin\<pm-build>\codex.exe`,
			wantVersioned: true,
		},
		{
			name:          "wechat numeric build",
			path:          `C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\25558\extracted\runtime\WeChatAppEx.exe`,
			wantTemplate:  `C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\<pm-build>\extracted\runtime\WeChatAppEx.exe`,
			wantVersioned: true,
		},
		{
			name:          "go toolchain",
			path:          `C:\Users\younc\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.26.3.windows-amd64\bin\go.exe`,
			wantTemplate:  `C:\Users\younc\go\pkg\mod\golang.org\toolchain@v<pm-version>-go<pm-version>.windows-amd64\bin\go.exe`,
			wantVersioned: true,
		},
		{
			name:          "nvidia driver package",
			path:          `C:\Windows\System32\DriverStore\FileRepository\nv_dispig.inf_amd64_f4c7a2fd13e0f763\Display.NvContainer\NVDisplay.Container.exe`,
			wantTemplate:  `C:\Windows\System32\DriverStore\FileRepository\nv_dispig.inf_amd64_<pm-build>\Display.NvContainer\NVDisplay.Container.exe`,
			wantVersioned: true,
		},
		{
			name:          "normal system binary",
			path:          `C:\Windows\System32\svchost.exe`,
			wantTemplate:  `C:\Windows\System32\svchost.exe`,
			wantVersioned: false,
		},
		{
			name:          "binary name with digits",
			path:          `C:\Tools\7z.exe`,
			wantTemplate:  `C:\Tools\7z.exe`,
			wantVersioned: false,
		},
		{
			name:          "four digit year is not a build",
			path:          `C:\app\2022\foo.exe`,
			wantTemplate:  `C:\app\2022\foo.exe`,
			wantVersioned: false,
		},
		{
			name:          "five digit build",
			path:          `C:\app\20089\foo.exe`,
			wantTemplate:  `C:\app\<pm-build>\foo.exe`,
			wantVersioned: true,
		},
		{
			name:          "non hex random directory",
			path:          `C:\Users\younc\AppData\Roaming\npm\node_modules\@opencode\.cli-1GeVYklb\bin\opencode.exe`,
			wantTemplate:  `C:\Users\younc\AppData\Roaming\npm\node_modules\@opencode\.cli-1GeVYklb\bin\opencode.exe`,
			wantVersioned: false,
		},
		{
			name:          "python install root",
			path:          `D:\app\Python310\python.exe`,
			wantTemplate:  `D:\app\Python310\python.exe`,
			wantVersioned: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			gotTemplate, gotVersioned := versionPathTemplate(testCase.path)
			if gotTemplate != testCase.wantTemplate {
				t.Fatalf("template: got %q, want %q", gotTemplate, testCase.wantTemplate)
			}
			if gotVersioned != testCase.wantVersioned {
				t.Fatalf("versioned: got %v, want %v", gotVersioned, testCase.wantVersioned)
			}
		})
	}
}

func TestVersionPathTemplateKeepsBinaryName(t *testing.T) {
	template, versioned := versionPathTemplate(`C:\Apps\Foo1.2.3\foo1.2.3.exe`)
	if !versioned {
		t.Fatal("expected a versioned template")
	}
	if !strings.HasSuffix(template, `\foo1.2.3.exe`) {
		t.Fatalf("binary name must not be normalized, got %q", template)
	}
}

func TestVersionPathTemplateDifferentProducts(t *testing.T) {
	cases := [][2]string{
		{
			`C:\Program Files (x86)\Google\GoogleUpdater\159.0.8140.0\updater.exe`,
			`D:\app\LeiGod_Acc\resources\leishenSdk\updater.exe`,
		},
		{
			`C:\Windows\System32\WerFault.exe`,
			`C:\Windows\SysWOW64\WerFault.exe`,
		},
		{
			`C:\Windows\System32\curl.exe`,
			`D:\app\Git\mingw64\bin\curl.exe`,
		},
		{
			`C:\Users\younc\.bun\install\global\node_modules\opencode-ai\bin\opencode.exe`,
			`C:\Users\younc\AppData\Roaming\npm\node_modules\@opencode\cli\bin\opencode.exe`,
		},
		{
			`D:\app\Python310\python.exe`,
			`C:\Python312\python.exe`,
		},
		{
			`C:\Program Files\AntiCheatExpert\SGuard\x64\SGuardUpdate64.exe`,
			`D:\app\WeGameApps\Game\AntiCheatExpert\SGuard\x64\SGuardUpdate64.exe`,
		},
	}

	for _, pair := range cases {
		first, firstVersioned := versionPathTemplate(pair[0])
		second, secondVersioned := versionPathTemplate(pair[1])
		if templateGroupKey(first) == templateGroupKey(second) {
			t.Fatalf("different products must not share a template:\n%s\n%s", pair[0], pair[1])
		}
		if firstVersioned || secondVersioned {
			// Versioning is allowed, but the full templates still differ.
			if templateGroupKey(first) == templateGroupKey(second) {
				t.Fatalf("unexpected template match for %q and %q", pair[0], pair[1])
			}
		}
	}
}

func TestVersionTemplateRegex(t *testing.T) {
	expression, ok := versionTemplateRegex(edgeTemplate)
	if !ok {
		t.Fatal("expected a regex for the edge template")
	}
	regex, err := regexp.Compile(expression)
	if err != nil {
		t.Fatalf("generated regex does not compile: %s", err)
	}

	for _, path := range []string{edgePath158, edgePath153, edgePathNew} {
		if !regex.MatchString(path) {
			t.Fatalf("regex must match versioned path %q", path)
		}
	}

	for _, path := range []string{
		`C:\Program Files (x86)\Microsoft\EdgeWebView\Application\158.0.4370.61\other.exe`,
		`C:\Other\Microsoft\EdgeWebView\Application\158.0.4370.61\msedgewebview2.exe`,
		edgePath158 + `\extra`,
		`C:\Program Files (x86)\Microsoft\EdgeWebView\Application\158.0.4370.61\MSEDGEWEBVIEW2.EXE.bak`,
	} {
		if regex.MatchString(path) {
			t.Fatalf("regex must not match %q", path)
		}
	}

	// Parentheses and dots in the prefix must be literal.
	if regex.MatchString(`C:\Program Files x86\Microsoft\EdgeWebView\Application\158.0.4370.61\msedgewebview2.exe`) {
		t.Fatal("unescaped parentheses leaked into the regex")
	}

	if runtime.GOOS == "windows" && !regex.MatchString(strings.ToUpper(edgePath158)) {
		t.Fatal("regex must be case-insensitive on windows")
	}
}

func TestNewPathFingerprints(t *testing.T) {
	fingerprints := newPathFingerprints(edgePath158)
	if len(fingerprints) != 2 {
		t.Fatalf("expected exact and regex fingerprints, got %d", len(fingerprints))
	}
	if fingerprints[0].Type != FingerprintTypePathID ||
		fingerprints[0].Operation != FingerprintOperationEqualsID ||
		fingerprints[0].Value != edgePath158 {
		t.Fatalf("unexpected exact fingerprint: %+v", fingerprints[0])
	}
	if fingerprints[1].Type != FingerprintTypePathID ||
		fingerprints[1].Operation != FingerprintOperationRegexID {
		t.Fatalf("unexpected regex fingerprint: %+v", fingerprints[1])
	}
	regex, err := regexp.Compile(fingerprints[1].Value)
	if err != nil {
		t.Fatalf("regex fingerprint does not compile: %s", err)
	}
	if !regex.MatchString(edgePathNew) {
		t.Fatal("regex fingerprint must match a newer version")
	}

	normal := newPathFingerprints(`C:\Windows\System32\svchost.exe`)
	if len(normal) != 1 {
		t.Fatalf("non-versioned path must keep a single fingerprint, got %d", len(normal))
	}
}

func TestGeneratedRegexFingerprintMatchesNewVersion(t *testing.T) {
	parsed, err := ParseFingerprints(newPathFingerprints(edgePath158), "")
	if err != nil {
		t.Fatalf("failed to parse generated fingerprints: %s", err)
	}

	var matched bool
	for _, fingerprint := range parsed.pathPrints {
		if fingerprint.Match(edgePathNew) > 0 {
			matched = true
		}
	}
	if !matched {
		t.Fatal("generated regex fingerprint did not match the new version")
	}
}

func TestGroupProfilesByPathTemplate(t *testing.T) {
	edge158 := testProfile("Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	edge153 := testProfile("Edge WebView2", edgePath153, 200, 0, "- 2.2.2.2", "- 3.3.3.3")
	edgeOther := testProfile("Other", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\158.0.4370.61\other.exe`, 300, 0)

	tagProfile := testProfile("Tagged", edgePath158, 400, 0)
	tagProfile.Fingerprints = append(tagProfile.Fingerprints, Fingerprint{
		Type:      FingerprintTypeTagID,
		Key:       "service",
		Operation: FingerprintOperationEqualsID,
		Value:     "yes",
	})

	internalProfile := testProfile("Internal", edgePath158, 500, 0)
	internalProfile.Internal = true

	regexProfile := testProfile("Regex", edgePath158, 600, 0)
	regexProfile.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationRegexID,
		Value:     `(?i)^C:\Program Files \(x86\)\\Microsoft\\EdgeWebView\\Application\\[^\\]+\\msedgewebview2\.exe$`,
	}}

	python310 := testProfile("Python 3.10", `D:\app\Python310\python.exe`, 700, 0)
	python312 := testProfile("Python 3.12", `C:\Python312\python.exe`, 800, 0)

	groups := groupProfilesByPathTemplate([]*Profile{
		edge158, edge153, edgeOther, tagProfile, internalProfile, regexProfile, python310, python312,
	})

	var edgeGroup *pathTemplateGroup
	for _, group := range groups {
		if templateGroupKey(group.template) == templateGroupKey(edgeTemplate) {
			edgeGroup = group
		}
	}
	if edgeGroup == nil {
		t.Fatal("edge profiles were not grouped")
	}
	if len(edgeGroup.profiles) != 2 {
		t.Fatalf("edge group must contain both versions, got %d", len(edgeGroup.profiles))
	}
	if !edgeGroup.versioned || !edgeGroup.hasVersionVariants() {
		t.Fatal("edge group must be versioned and have multiple variants")
	}

	// The other executable and the profiles with extra fingerprint types must
	// not be part of the edge group.
	for _, profile := range edgeGroup.profiles {
		if profile == edgeOther || profile == tagProfile || profile == internalProfile || profile == regexProfile {
			t.Fatalf("unexpected profile in edge group: %s", profile.Name)
		}
	}

	if templateGroupKey(mustProfileTemplate(t, python310)) == templateGroupKey(mustProfileTemplate(t, python312)) {
		t.Fatal("different python install roots must not share a template")
	}
}

func TestGroupProfilesByPathTemplateCaseOnly(t *testing.T) {
	path := `C:\Tools\Same.exe`
	upper := `C:\Tools\SAME.EXE`

	first := testProfile("First", path, 100, 0)
	second := testProfile("Second", upper, 200, 0)

	groups := groupProfilesByPathTemplate([]*Profile{first, second})
	if runtime.GOOS == "windows" {
		if len(groups) != 1 || len(groups[0].profiles) != 2 {
			t.Fatalf("case variants must group on windows, got %d groups", len(groups))
		}
		if groups[0].versioned || groups[0].hasVersionVariants() {
			t.Fatal("case-only group must not be versioned")
		}
	} else {
		if len(groups) != 2 {
			t.Fatalf("case variants must stay separate outside windows, got %d groups", len(groups))
		}
	}
}

func TestVersionTemplateRegexBuildPlaceholders(t *testing.T) {
	cases := []struct {
		name       string
		path       string
		matches    []string
		notMatches []string
	}{
		{
			name: "wechat build",
			path: `C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\25558\extracted\runtime\WeChatAppEx.exe`,
			matches: []string{
				`C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\20089\extracted\runtime\WeChatAppEx.exe`,
				`C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\25364\extracted\runtime\WeChatAppEx.exe`,
			},
			notMatches: []string{
				`C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\25558\extracted\runtime\Other.exe`,
				`C:\Other\RadiumWMPF\25558\extracted\runtime\WeChatAppEx.exe`,
			},
		},
		{
			name: "vs code build",
			path: `D:\app\Microsoft VS Code\645f29cc31\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`,
			matches: []string{
				`D:\app\Microsoft VS Code\a44adf7f53\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`,
			},
			notMatches: []string{
				`D:\app\Microsoft VS Code\a44adf7f53\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\other.exe`,
				`D:\app\Other VS Code\a44adf7f53\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`,
			},
		},
		{
			name: "go toolchain",
			path: `C:\Users\younc\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.26.3.windows-amd64\bin\go.exe`,
			matches: []string{
				`C:\Users\younc\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.24.0.windows-amd64\bin\go.exe`,
			},
			notMatches: []string{
				`C:\Users\younc\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.24.0.windows-amd64\bin\other.exe`,
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			template, versioned := versionPathTemplate(testCase.path)
			if !versioned {
				t.Fatalf("expected a versioned path: %s", testCase.path)
			}
			expression, ok := versionTemplateRegex(template)
			if !ok {
				t.Fatal("expected a template regex")
			}
			regex, err := regexp.Compile(expression)
			if err != nil {
				t.Fatalf("generated regex does not compile: %s", err)
			}
			for _, path := range testCase.matches {
				if !regex.MatchString(path) {
					t.Fatalf("regex must match %q; template %q", path, template)
				}
			}
			for _, path := range testCase.notMatches {
				if regex.MatchString(path) {
					t.Fatalf("regex must not match %q; template %q", path, template)
				}
			}
		})
	}
}

func TestNewPathFingerprintsBuildPath(t *testing.T) {
	path := `D:\app\Microsoft VS Code\645f29cc31\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`
	fingerprints := newPathFingerprints(path)
	if len(fingerprints) != 2 {
		t.Fatalf("expected exact and regex fingerprints, got %d", len(fingerprints))
	}
	regex, err := regexp.Compile(fingerprints[1].Value)
	if err != nil {
		t.Fatalf("regex fingerprint does not compile: %s", err)
	}
	if !regex.MatchString(`D:\app\Microsoft VS Code\a44adf7f53\resources\app\node_modules.asar.unpacked\@vscode\vsce-sign\bin\vsce-sign.exe`) {
		t.Fatal("regex fingerprint must match another build")
	}
}

func TestVersionTemplateRegexNoPlaceholder(t *testing.T) {
	if _, ok := versionTemplateRegex(`C:\Windows\System32\svchost.exe`); ok {
		t.Fatal("a non-versioned template must not produce a regex")
	}
}

func TestVersionPathTemplateEmpty(t *testing.T) {
	template, versioned := versionPathTemplate("   ")
	if template != "" || versioned {
		t.Fatalf("empty path must stay empty, got %q versioned=%v", template, versioned)
	}
}

func TestGroupProfilesByPathTemplateMultipleFingerprints(t *testing.T) {
	sameTemplate := &Profile{
		Name: "Same Template",
		Fingerprints: []Fingerprint{
			{Type: FingerprintTypePathID, Operation: FingerprintOperationEqualsID, Value: edgePath158},
			{Type: FingerprintTypePathID, Operation: FingerprintOperationEqualsID, Value: strings.ToUpper(edgePath158)},
		},
	}
	if runtime.GOOS != "windows" {
		// The uppercase variant is only the same template on case-folding systems.
		sameTemplate.Fingerprints = sameTemplate.Fingerprints[:1]
	}

	differentTemplate := &Profile{
		Name: "Different Template",
		Fingerprints: []Fingerprint{
			{Type: FingerprintTypePathID, Operation: FingerprintOperationEqualsID, Value: edgePath158},
			{Type: FingerprintTypePathID, Operation: FingerprintOperationEqualsID, Value: `C:\Other\msedgewebview2.exe`},
		},
	}

	groups := groupProfilesByPathTemplate([]*Profile{sameTemplate, differentTemplate})
	if len(groups) != 1 {
		t.Fatalf("only the same-template profile must be grouped, got %d groups", len(groups))
	}
	if groups[0].profiles[0] != sameTemplate {
		t.Fatal("unexpected profile in group")
	}
	if !groups[0].versioned {
		t.Fatal("edge profile must be versioned")
	}
}

func TestGroupProfilesByPathTemplateDifferentProducts(t *testing.T) {
	pairs := [][2]string{
		{
			`C:\Program Files (x86)\Google\GoogleUpdater\159.0.8140.0\updater.exe`,
			`D:\app\LeiGod_Acc\resources\leishenSdk\updater.exe`,
		},
		{
			`C:\Windows\System32\WerFault.exe`,
			`C:\Windows\SysWOW64\WerFault.exe`,
		},
		{
			`C:\Windows\System32\curl.exe`,
			`D:\app\Git\mingw64\bin\curl.exe`,
		},
		{
			`C:\Users\younc\.bun\install\global\node_modules\opencode-ai\bin\opencode.exe`,
			`C:\Users\younc\AppData\Roaming\npm\node_modules\@opencode\cli\bin\opencode.exe`,
		},
		{
			`D:\app\Python310\python.exe`,
			`C:\Python312\python.exe`,
		},
	}

	for _, pair := range pairs {
		first := testProfile("First", pair[0], 100, 0)
		second := testProfile("Second", pair[1], 200, 0)
		groups := groupProfilesByPathTemplate([]*Profile{first, second})
		for _, group := range groups {
			if len(group.profiles) > 1 {
				t.Fatalf("different products must stay in separate groups: %q and %q", pair[0], pair[1])
			}
		}
	}
}

func TestMergeProfileConfigRuleTimes(t *testing.T) {
	primary := testProfile("Primary", edgePath158, 100, 0, "- 1.1.1.1", "- 2.2.2.2")
	secondary := testProfile("Secondary", edgePath153, 200, 0, "- 2.2.2.2", "- 3.3.3.3")
	writeRuleEditTimes(primary, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 100,
		"filter/endpoints|-|2.2.2.2": 150,
	})
	writeRuleEditTimes(secondary, map[string]int64{
		"filter/endpoints|-|2.2.2.2": 250,
		"filter/endpoints|-|3.3.3.3": 300,
	})

	mergeProfileConfig(primary, secondary)

	times := readRuleEditTimes(primary.Config)
	if times["filter/endpoints|-|1.1.1.1"] != 100 ||
		times["filter/endpoints|-|2.2.2.2"] != 150 ||
		times["filter/endpoints|-|3.3.3.3"] != 300 {
		t.Fatalf("unexpected merged rule timestamps: %v", times)
	}

	rules := readRuleList(primary.Config, cfgKeyEndpoints)
	if len(rules) != 3 {
		t.Fatalf("unexpected merged rules: %v", rules)
	}
}

func TestGroupProfilesWithGeneratedRegex(t *testing.T) {
	exact := testProfile("Edge", edgePath158, 100, 0, "- 1.1.1.1")
	merged := testProfile("Edge", edgePath153, 200, 0, "- 2.2.2.2")
	merged.Fingerprints = newPathFingerprints(edgePath153)

	groups := groupProfilesByPathTemplate([]*Profile{exact, merged})
	edgeGroup := findPathTemplateGroup(t, groups, edgeTemplate)
	if len(edgeGroup.profiles) != 2 {
		t.Fatalf("profiles with the generated template regex must stay groupable, got %d", len(edgeGroup.profiles))
	}

	unrelated := testProfile("Edge", edgePath158, 300, 0)
	unrelated.Fingerprints = append(unrelated.Fingerprints, Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationRegexID,
		Value:     `.*`,
	})
	groups = groupProfilesByPathTemplate([]*Profile{unrelated})
	if len(groups) != 0 {
		t.Fatal("an unanchored unrelated regex must prevent template grouping")
	}

	notMatching := testProfile("Edge", edgePath158, 400, 0)
	notMatching.Fingerprints = append(notMatching.Fingerprints, Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationRegexID,
		Value:     `^C:\\Other\\msedgewebview2\.exe$`,
	})
	groups = groupProfilesByPathTemplate([]*Profile{notMatching})
	if len(groups) != 0 {
		t.Fatal("a regex that does not cover the exact path must prevent template grouping")
	}
}

func TestVersionPathTemplateWildcardSegment(t *testing.T) {
	template, versioned := versionPathTemplate(`C:\Program Files (x86)\Microsoft\EdgeWebView\Application\*\msedgewebview2.exe`)
	if !versioned {
		t.Fatal("a wildcard version segment must be versioned")
	}
	if templateGroupKey(template) != templateGroupKey(edgeTemplate) {
		t.Fatalf("wildcard template does not match the edge template: %q", template)
	}
}

func TestGroupProfilesByPathTemplateWildcard(t *testing.T) {
	exact := testProfile("Microsoft Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	wildcard := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\*\msedgewebview2.exe`, 200, 0, "- 2.2.2.2")

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{exact, wildcard}), edgeTemplate)
	if len(group.profiles) != 2 {
		t.Fatalf("wildcard profile must join the version group, got %d", len(group.profiles))
	}
}

func TestDeduplicatePathRegexFingerprints(t *testing.T) {
	expression, ok := versionTemplateRegex(edgeTemplate)
	if !ok {
		t.Fatal("failed to build test regex")
	}

	profile := testProfile("Edge", edgePath158, 100, 0)
	profile.Fingerprints = []Fingerprint{
		{Type: FingerprintTypePathID, Operation: FingerprintOperationEqualsID, Value: edgePath158},
		{Type: FingerprintTypePathID, Operation: FingerprintOperationRegexID, Value: expression},
		{Type: FingerprintTypePathID, Operation: FingerprintOperationRegexID, Value: expression},
		{Type: FingerprintTypePathID, Operation: FingerprintOperationRegexID, Value: `^C:\\Other\\msedgewebview2\.exe$`},
		{Type: FingerprintTypeTagID, Key: "service", Operation: FingerprintOperationEqualsID, Value: "yes"},
	}

	if !deduplicatePathRegexFingerprints(profile) {
		t.Fatal("expected duplicate regex fingerprints to be removed")
	}
	if len(profile.Fingerprints) != 4 {
		t.Fatalf("expected four fingerprints after cleanup, got %d", len(profile.Fingerprints))
	}

	var same, other int
	for _, fingerprint := range profile.Fingerprints {
		if fingerprint.Operation != FingerprintOperationRegexID {
			continue
		}
		if fingerprint.Value == expression {
			same++
		} else {
			other++
		}
	}
	if same != 1 || other != 1 {
		t.Fatalf("unexpected regex fingerprints after cleanup: same=%d other=%d", same, other)
	}
}

func TestPreparePathTemplateMergeKeepsSingleRegex(t *testing.T) {
	prefixProfile := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`, 100, 0, "- 1.1.1.1", "- 2.2.2.2")
	prefixProfile.PresentationPath = edgePath158
	prefixProfile.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	}}

	exactProfile := testProfile("Microsoft Edge WebView2", edgePath153, 200, 0, "- 3.3.3.3")
	exactProfile.Fingerprints = newPathFingerprints(edgePath153)

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{prefixProfile, exactProfile}), edgeTemplate)
	primary, secondaries := preparePathTemplateMerge(group)
	if primary != prefixProfile {
		t.Fatal("profile with more rules must be the primary")
	}
	if len(secondaries) != 1 {
		t.Fatalf("expected one secondary, got %d", len(secondaries))
	}

	for _, fingerprint := range primary.Fingerprints {
		if fingerprint.Operation == FingerprintOperationRegexID {
			t.Fatal("primary must not get a second regex when a secondary already has one")
		}
	}
	var regexCount int
	for _, fingerprint := range exactProfile.Fingerprints {
		if fingerprint.Operation == FingerprintOperationRegexID {
			regexCount++
		}
	}
	if regexCount != 1 {
		t.Fatalf("secondary must keep its single regex, got %d", regexCount)
	}
}

func TestProfilePathTemplateWithPrefixAndRegex(t *testing.T) {
	profile := testProfile("Microsoft Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	profile.Fingerprints = append(newPathFingerprints(edgePath158), Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	})

	template, versioned, ok := profilePathTemplate(profile)
	if !ok || !versioned {
		t.Fatal("a merged profile with exact, prefix and regex fingerprints must stay groupable")
	}
	if templateGroupKey(template) != templateGroupKey(edgeTemplate) {
		t.Fatalf("unexpected template: %q", template)
	}

	notParent := testProfile("Microsoft Edge WebView2", edgePath158, 200, 0)
	notParent.Fingerprints = append(newPathFingerprints(edgePath158), Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\`,
	})
	if _, _, ok := profilePathTemplate(notParent); ok {
		t.Fatal("a prefix that is not the version parent must not be accepted")
	}
}

func TestGroupProfilesWithPrefixAndWildcard(t *testing.T) {
	merged := testProfile("Microsoft Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1", "- 2.2.2.2")
	merged.Fingerprints = append(newPathFingerprints(edgePath158), Fingerprint{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	})

	wildcard := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\*\msedgewebview2.exe`, 200, 0, "- 3.3.3.3")

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{merged, wildcard}), edgeTemplate)
	if len(group.profiles) != 2 {
		t.Fatalf("merged profile and wildcard profile must group, got %d", len(group.profiles))
	}

	primary, secondaries := preparePathTemplateMerge(group)
	if primary != merged || len(secondaries) != 1 {
		t.Fatal("profile with more rules must be the primary")
	}
	rules := readRuleList(primary.Config, cfgKeyEndpoints)
	if len(rules) != 3 {
		t.Fatalf("rules from the wildcard profile were not merged: %v", rules)
	}
}

func TestVersionChildTemplate(t *testing.T) {
	edgePrefix := `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`
	if !isVersionChildTemplate(edgeTemplate, edgePrefix) {
		t.Fatal("edge prefix must be recognized as the version parent")
	}

	wechatTemplate := `C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\<pm-build>\extracted\runtime\WeChatAppEx.exe`
	wechatPrefix := `C:\Users\younc\AppData\Roaming\Tencent\xwechat\xplugin\Plugins\RadiumWMPF\`
	if !isVersionChildTemplate(wechatTemplate, wechatPrefix) {
		t.Fatal("wechat prefix must be recognized as the version parent")
	}

	if isVersionChildTemplate(edgeTemplate, `C:\Program Files (x86)\Microsoft\`) {
		t.Fatal("a prefix that is not the immediate version parent must not match")
	}
	if isVersionChildTemplate(edgeTemplate, `C:\Program Files\Other\`) {
		t.Fatal("an unrelated prefix must not match")
	}
}

func TestAttachVersionParentPrefixProfiles(t *testing.T) {
	edge158 := testProfile("Microsoft Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	edge153 := testProfile("Microsoft Edge WebView2", edgePath153, 200, 0, "- 2.2.2.2")
	edgePrefix := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`, 300, 0, "- 3.3.3.3", "- 4.4.4.4")
	edgePrefix.PresentationPath = edgePath158
	edgePrefix.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	}}

	differentApp := testProfile("Other", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`, 400, 0)
	differentApp.PresentationPath = `C:\Tools\other.exe`
	differentApp.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	}}

	notImmediate := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\`, 500, 0)
	notImmediate.PresentationPath = edgePath158
	notImmediate.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\`,
	}}

	extraFingerprint := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`, 600, 0)
	extraFingerprint.PresentationPath = edgePath158
	extraFingerprint.Fingerprints = []Fingerprint{
		{
			Type:      FingerprintTypePathID,
			Operation: FingerprintOperationPrefixID,
			Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
		},
		{
			Type:      FingerprintTypeTagID,
			Key:       "service",
			Operation: FingerprintOperationEqualsID,
			Value:     "yes",
		},
	}

	groups := groupProfilesByPathTemplate([]*Profile{
		edge158, edge153, edgePrefix, differentApp, notImmediate, extraFingerprint,
	})

	edgeGroup := findPathTemplateGroup(t, groups, edgeTemplate)
	if len(edgeGroup.profiles) != 3 {
		t.Fatalf("expected exact profiles and the version-parent prefix profile, got %d", len(edgeGroup.profiles))
	}

	var foundPrefix bool
	for _, profile := range edgeGroup.profiles {
		if profile == edgePrefix {
			foundPrefix = true
		}
		if profile == differentApp || profile == notImmediate || profile == extraFingerprint {
			t.Fatalf("unexpected profile attached to the edge group: %s", profile.Name)
		}
	}
	if !foundPrefix {
		t.Fatal("version-parent prefix profile was not attached")
	}
}

func TestPreparePathTemplateMergeWithPrefix(t *testing.T) {
	exact := testProfile("Microsoft Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	prefixPrefix := testProfile("Microsoft Edge WebView2", `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`, 200, 0, "- 2.2.2.2", "- 3.3.3.3")
	prefixPrefix.PresentationPath = edgePath158
	prefixPrefix.Fingerprints = []Fingerprint{{
		Type:      FingerprintTypePathID,
		Operation: FingerprintOperationPrefixID,
		Value:     `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\`,
	}}

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{exact, prefixPrefix}), edgeTemplate)
	primary, secondaries := preparePathTemplateMerge(group)
	if primary == nil || len(secondaries) != 1 {
		t.Fatal("expected the prefix profile to participate in the merge")
	}
	if primary != prefixPrefix {
		t.Fatal("the profile with more rules must be the primary")
	}

	rules := readRuleList(primary.Config, cfgKeyEndpoints)
	if len(rules) != 3 {
		t.Fatalf("rules from both profiles must be merged, got %v", rules)
	}

	var hasPrefixFingerprint, hasRegexFingerprint bool
	for _, fingerprint := range primary.Fingerprints {
		if fingerprint.Operation == FingerprintOperationPrefixID {
			hasPrefixFingerprint = true
		}
		if fingerprint.Operation == FingerprintOperationRegexID {
			hasRegexFingerprint = true
		}
	}
	if !hasPrefixFingerprint {
		t.Fatal("the version-parent prefix fingerprint must be kept")
	}
	if !hasRegexFingerprint {
		t.Fatal("the version template regex must be added")
	}
}

func TestMergeProfileConfigFreezesMissingRuleTimes(t *testing.T) {
	primary := testProfile("Primary", edgePath158, 100, 1000, "- 1.1.1.1")
	secondary := testProfile("Secondary", edgePath153, 200, 2000, "- 2.2.2.2")

	mergeProfileConfig(primary, secondary)

	times := readRuleEditTimes(primary.Config)
	if times["filter/endpoints|-|1.1.1.1"] != 1000 {
		t.Fatalf("primary rule must be frozen at the primary profile time: %v", times)
	}
	if times["filter/endpoints|-|2.2.2.2"] != 2000 {
		t.Fatalf("secondary rule must be frozen at the secondary profile time: %v", times)
	}
}

func TestPreparePathTemplateMerge(t *testing.T) {
	primaryProfile := testProfile("Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	secondaryProfile := testProfile("Edge WebView2", edgePath153, 200, 0, "- 2.2.2.2")

	writeRuleEditTimes(primaryProfile, map[string]int64{
		"filter/endpoints|-|1.1.1.1": 100,
	})
	writeRuleEditTimes(secondaryProfile, map[string]int64{
		"filter/endpoints|-|2.2.2.2": 200,
	})

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{primaryProfile, secondaryProfile}), edgeTemplate)
	primary, secondaries := preparePathTemplateMerge(group)
	if primary == nil || len(secondaries) != 1 {
		t.Fatal("expected one primary and one secondary")
	}
	if primary != primaryProfile {
		t.Fatal("profile with more rules must be the primary")
	}

	rules := readRuleList(primary.Config, cfgKeyEndpoints)
	if len(rules) != 2 || rules[0] != "- 1.1.1.1" || rules[1] != "- 2.2.2.2" {
		t.Fatalf("rules were not merged: %v", rules)
	}

	times := readRuleEditTimes(primary.Config)
	if times["filter/endpoints|-|1.1.1.1"] != 100 || times["filter/endpoints|-|2.2.2.2"] != 200 {
		t.Fatalf("rule timestamps were not merged: %v", times)
	}

	var regexFingerprints int
	for _, fingerprint := range primary.Fingerprints {
		if fingerprint.Type == FingerprintTypePathID && fingerprint.Operation == FingerprintOperationRegexID {
			regexFingerprints++
			regex, err := regexp.Compile(fingerprint.Value)
			if err != nil {
				t.Fatalf("template regex does not compile: %s", err)
			}
			if !regex.MatchString(edgePathNew) {
				t.Fatal("template regex does not match a newer version")
			}
		}
	}
	if regexFingerprints != 1 {
		t.Fatalf("expected exactly one template regex, got %d", regexFingerprints)
	}
}

func TestPreparePathTemplateMergeCaseOnly(t *testing.T) {
	first := testProfile("Same", `C:\Tools\Same.exe`, 100, 0)
	second := testProfile("Same", `C:\Tools\SAME.EXE`, 200, 0)

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{first, second}), `C:\Tools\Same.exe`)
	primary, secondaries := preparePathTemplateMerge(group)
	if runtime.GOOS != "windows" {
		if primary != nil {
			t.Fatal("case-only group must not merge outside windows")
		}
		return
	}
	if primary == nil || len(secondaries) != 1 {
		t.Fatal("expected a case-only merge on windows")
	}
	for _, fingerprint := range primary.Fingerprints {
		if fingerprint.Operation == FingerprintOperationRegexID {
			t.Fatal("case-only merge must not add a version regex")
		}
	}
}

func TestPreparePathTemplateMergeSameVersionTwice(t *testing.T) {
	first := testProfile("Edge WebView2", edgePath158, 100, 0, "- 1.1.1.1")
	second := testProfile("Edge WebView2", edgePath158, 200, 0)

	group := findPathTemplateGroup(t, groupProfilesByPathTemplate([]*Profile{first, second}), edgeTemplate)
	primary, secondaries := preparePathTemplateMerge(group)
	if primary == nil || len(secondaries) != 1 {
		t.Fatal("expected a merge for duplicate records of the same version")
	}
	for _, fingerprint := range primary.Fingerprints {
		if fingerprint.Operation == FingerprintOperationRegexID {
			t.Fatal("same-version duplicates must not add a version regex")
		}
	}
}

func mustProfileTemplate(t *testing.T, p *Profile) string {
	t.Helper()
	template, _, ok := profilePathTemplate(p)
	if !ok {
		t.Fatalf("profile %q is not eligible for path template grouping", p.Name)
	}
	return template
}

func findPathTemplateGroup(t *testing.T, groups []*pathTemplateGroup, template string) *pathTemplateGroup {
	t.Helper()
	want := templateGroupKey(template)
	for _, group := range groups {
		if templateGroupKey(group.template) == want {
			return group
		}
	}
	t.Fatalf("no group found for template %q", template)
	return nil
}
