package assets

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const (
	ompPackageName    = "@jonathan5p/gentle-ai-light"
	ompPackageVersion = "0.1.0"
)

var (
	ompSDDAgents = []string{
		"sdd-apply", "sdd-archive", "sdd-design", "sdd-explore", "sdd-init", "sdd-onboard",
		"sdd-proposal", "sdd-spec", "sdd-status", "sdd-sync", "sdd-tasks", "sdd-verify",
	}
	ompJudgmentAgents = []string{"jd-fix-agent", "jd-judge-a", "jd-judge-b"}
	ompCommands       = []string{
		"judgment-day", "sdd-apply", "sdd-archive", "sdd-continue", "sdd-explore", "sdd-ff",
		"sdd-init", "sdd-new", "sdd-onboard", "sdd-status", "sdd-sync", "sdd-verify",
	}
	forbiddenRuntimePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)receipt-driven|\bRDD\b|gentle-ai review|reviewGate|receipt\.json|gate-context`),
		regexp.MustCompile(`(?i)sdd-attempt|parent-lifecycle|native authority|ask_user_question|subagent_`),
		regexp.MustCompile(`(?i)review-(risk|readability|reliability|resilience|refuter)|4r-review`),
		regexp.MustCompile(`(?i)(^|[\\/])\.pi([\\/]|$)`),
		regexp.MustCompile(`(?m)^model:\s*"@`),
	}
)

func TestOMPPackageManifestIsInstallable(t *testing.T) {
	root := filepath.Join("..", "..")
	body, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		t.Fatalf("read package.json: %v", err)
	}

	var manifest struct {
		Name       string         `json:"name"`
		Version    string         `json:"version"`
		Private    bool           `json:"private"`
		Type       string         `json:"type"`
		License    string         `json:"license"`
		PI         map[string]any `json:"pi"`
		OMP        map[string]any `json:"omp"`
		Repository map[string]any `json:"repository"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("parse package.json: %v", err)
	}
	if manifest.Name != ompPackageName {
		t.Errorf("package name = %q, want %q", manifest.Name, ompPackageName)
	}
	if manifest.Version != ompPackageVersion {
		t.Errorf("package version = %q, want %q", manifest.Version, ompPackageVersion)
	}
	if manifest.Private {
		t.Error("Git-installed OMP package must not be private")
	}
	if manifest.Type != "commonjs" {
		t.Errorf("package type = %q, want commonjs to preserve repository Node harnesses", manifest.Type)
	}
	if manifest.License != "MIT" {
		t.Errorf("package license = %q, want MIT", manifest.License)
	}
	if manifest.OMP == nil {
		t.Fatal("package.json must declare an omp manifest")
	}
	extensions, ok := manifest.OMP["extensions"].([]any)
	if !ok || len(extensions) != 1 || extensions[0] != "./omp-plugin.mjs" {
		t.Errorf("omp.extensions = %#v, want [./omp-plugin.mjs]", manifest.OMP["extensions"])
	}
	if _, err := os.Stat(filepath.Join(root, "omp-plugin.mjs")); err != nil {
		t.Errorf("declared OMP extension entry: %v", err)
	}
	for key, want := range map[string][]any{
		"extensions": {"./omp-plugin.mjs"},
		"skills":     {"./skills"},
	} {
		got, ok := manifest.PI[key].([]any)
		if !ok || strings.Join(anyStrings(got), "\n") != strings.Join(anyStrings(want), "\n") {
			t.Errorf("pi.%s = %#v, want %#v", key, manifest.PI[key], want)
		}
	}
}

func TestOMPPluginEntrypointLoadsAsJavaScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is unavailable")
	}
	path := filepath.Join("..", "..", "omp-plugin.mjs")
	if output, err := exec.Command(node, path).CombinedOutput(); err != nil {
		t.Fatalf("load OMP plugin entrypoint: %v\n%s", err, output)
	}
}

func TestOMPDistributionContainsOnlySDDAndExplicitJudgmentAssets(t *testing.T) {
	root := filepath.Join("..", "..")
	assertMarkdownInventory(t, filepath.Join(root, "agents"), append(append([]string{}, ompSDDAgents...), ompJudgmentAgents...))
	assertMarkdownInventory(t, filepath.Join(root, "commands"), ompCommands)

	assertDirectoryInventory(t, filepath.Join(root, "skills"), []string{
		"gentle-sdd", "judgment-day", "sdd-apply", "sdd-archive", "sdd-design", "sdd-explore",
		"sdd-init", "sdd-onboard", "sdd-propose", "sdd-spec", "sdd-tasks", "sdd-verify",
	})
}

func TestOMPRuntimeAssetsUseNativeVocabularyAndContainNoRDD(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, dir := range []string{"agents", "commands"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || filepath.Ext(path) != ".md" {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := string(body)
			for _, pattern := range forbiddenRuntimePatterns {
				if pattern.MatchString(text) {
					t.Errorf("%s contains forbidden runtime vocabulary matching %s", path, pattern)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("scan %s: %v", dir, err)
		}
	}
}

func TestOMPJudgmentDayIsStandaloneAndExplicit(t *testing.T) {
	root := filepath.Join("..", "..")
	body, err := os.ReadFile(filepath.Join(root, "skills", "judgment-day", "SKILL.md"))
	if err != nil {
		t.Fatalf("read judgment-day skill: %v", err)
	}
	lower := strings.ToLower(string(body))
	for _, phrase := range []string{"explicit", "jd-judge-a", "jd-judge-b", "zero refuters", "issues no receipt"} {
		if !strings.Contains(lower, phrase) {
			t.Errorf("judgment-day skill must contain %q", phrase)
		}
	}
	for _, pattern := range forbiddenRuntimePatterns[:2] {
		if pattern.Match(body) {
			t.Errorf("judgment-day skill contains forbidden RDD/Pi vocabulary matching %s", pattern)
		}
	}
}

func TestOMPPackageLocksSourceProvenance(t *testing.T) {
	root := filepath.Join("..", "..")
	body, err := os.ReadFile(filepath.Join(root, "omp-package.lock.json"))
	if err != nil {
		t.Fatalf("read omp-package.lock.json: %v", err)
	}
	var lock struct {
		Source struct {
			Package   string `json:"package"`
			Version   string `json:"version"`
			Integrity string `json:"integrity"`
			Commit    string `json:"commit"`
		} `json:"source"`
		Fork struct {
			Upstream   string `json:"upstream"`
			BaseCommit string `json:"baseCommit"`
			Branch     string `json:"branch"`
		} `json:"fork"`
		Upgrade struct {
			TagPrefix string `json:"tagPrefix"`
			Install   string `json:"install"`
		} `json:"upgrade"`
		OMP struct {
			Minimum string `json:"minimum"`
			Tested  string `json:"tested"`
		} `json:"omp"`
	}
	if err := json.Unmarshal(body, &lock); err != nil {
		t.Fatalf("parse omp-package.lock.json: %v", err)
	}
	if lock.Source.Package != "gentle-pi" || lock.Source.Version != "0.14.0" {
		t.Errorf("source = %s@%s, want gentle-pi@0.14.0", lock.Source.Package, lock.Source.Version)
	}
	if lock.Source.Integrity != "sha512-azS1EpfRb3UaM9FR3tyxSzZOYs9BA94+d1Lcbit+Qm5aMvl4R7/rWLzHb6BIYv61H/sfxrFwSQCVGO47vfh88A==" {
		t.Error("unexpected source integrity")
	}
	if lock.Source.Commit != "c6c64bca850b95bdff046ca8450cb07d603bff6f" {
		t.Errorf("source commit = %q", lock.Source.Commit)
	}
	if lock.OMP.Minimum != "17.3.7" || lock.OMP.Tested != "17.3.7" {
		t.Errorf("OMP compatibility = minimum %q tested %q, want 17.3.7", lock.OMP.Minimum, lock.OMP.Tested)
	}
	if lock.Fork.Upstream != "Gentleman-Programming/gentle-ai" ||
		lock.Fork.BaseCommit != "a245f260" ||
		lock.Fork.Branch != "feat/omp-sdd-light" {
		t.Errorf("fork provenance = %#v", lock.Fork)
	}
	if lock.Upgrade.TagPrefix != "omp-v" ||
		lock.Upgrade.Install != "omp plugin install github:jonathan5p/gentle-ai-light#<tag>" {
		t.Errorf("upgrade contract = %#v", lock.Upgrade)
	}
}

func TestOMPPackageDocumentsInstallAndUpgrade(t *testing.T) {
	root := filepath.Join("..", "..")
	body, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	text := string(body)
	for _, phrase := range []string{
		"omp plugin link /home/jonathanroncancio/Documents/personal/gentle-ai-light",
		"omp plugin install github:jonathan5p/gentle-ai-light#omp-v0.1.0",
		"omp plugin install github:jonathan5p/gentle-ai-light#<new-tag>",
		"node scripts/export-omp-package.mjs --check",
		"/reload-plugins",
	} {
		if !strings.Contains(text, phrase) {
			t.Errorf("README.md must document %q", phrase)
		}
	}
}

func TestOMPPackageCITracksPinnedAndLatestOMP(t *testing.T) {
	root := filepath.Join("..", "..")
	body, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "omp-plugin.yml"))
	if err != nil {
		t.Fatalf("read OMP plugin workflow: %v", err)
	}
	text := string(body)
	for _, phrase := range []string{
		"17.3.7",
		"latest",
		"node scripts/export-omp-package.mjs --check",
		"go test ./internal/assets -run 'Test(OMP|JudgmentDay)' -count=1",
	} {
		if !strings.Contains(text, phrase) {
			t.Errorf("OMP plugin workflow must contain %q", phrase)
		}
	}
}

func assertMarkdownInventory(t *testing.T, dir string, expected []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	actual := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".md" {
			actual = append(actual, strings.TrimSuffix(entry.Name(), ".md"))
		}
	}
	sort.Strings(actual)
	expected = append([]string(nil), expected...)
	sort.Strings(expected)
	if strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Errorf("markdown inventory in %s = %v, want %v", dir, actual, expected)
	}
}

func assertDirectoryInventory(t *testing.T, dir string, expected []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	actual := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			actual = append(actual, entry.Name())
		}
	}
	sort.Strings(actual)
	expected = append([]string(nil), expected...)
	sort.Strings(expected)
	if strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Errorf("directory inventory in %s = %v, want %v", dir, actual, expected)
	}
}

func anyStrings(values []any) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			return nil
		}
		out = append(out, text)
	}
	return out
}
