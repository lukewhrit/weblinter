package main_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// binary is the weblinter executable built once for all end-to-end tests.
var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "weblinter-e2e")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "weblinter")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		panic("build failed: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// run executes weblinter on the clean fixture site; see runOn.
func run(t *testing.T, config string, args ...string) (string, int) {
	t.Helper()
	return runOn(t, "testdata/fixture-site", config, args...)
}

// runOn executes weblinter on the given site directory, from a temp dir
// containing the given weblinter.json (none if config is empty), and returns
// stdout and the exit code.
func runOn(t *testing.T, site, config string, args ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, "weblinter.json"), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fixture, err := filepath.Abs(site)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(binary, append([]string{fixture}, args...)...)
	cmd.Dir = dir
	var stdout strings.Builder
	cmd.Stdout = &stdout
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return stdout.String(), 0
	case errors.As(err, &exit):
		return stdout.String(), exit.ExitCode()
	default:
		t.Fatal(err)
		return "", -1
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name   string
		config string
		args   []string
		want   int
	}{
		{"recommended preset is clean", `{"extends": "recommended"}`, nil, 0},
		{"error fails the run", `{"rules": {"performance/page-weight": ["error", {"maxBytes": 10}]}}`, nil, 1},
		{"warning passes by default", `{"rules": {"performance/page-weight": ["warn", {"maxBytes": 10}]}}`, nil, 0},
		{"max-warnings 0 fails on warnings", `{"rules": {"performance/page-weight": ["warn", {"maxBytes": 10}]}}`, []string{"--max-warnings", "0"}, 1},
		{"unimplemented rule is skipped", `{"rules": {"seo/robots-txt": "error"}}`, nil, 0},
		{"unknown rule is a usage error", `{"rules": {"seo/nope": "warn"}}`, nil, 2},
		{"invalid severity is a usage error", `{"rules": {"performance/page-weight": "loud"}}`, nil, 2},
		{"unknown format is a usage error", `{"extends": "recommended"}`, []string{"--format", "xml"}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, code := run(t, tc.config, tc.args...)
			if code != tc.want {
				t.Errorf("exit code %d, want %d\noutput:\n%s", code, tc.want, out)
			}
		})
	}
}

func TestJSONOutput(t *testing.T) {
	out, code := run(t, `{"rules": {"performance/page-weight": ["error", {"maxBytes": 10}], "seo/robots-txt": "warn"}}`,
		"--format", "json")
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	var res struct {
		PageCount      int      `json:"pageCount"`
		ErrorCount     int      `json:"errorCount"`
		NotImplemented []string `json:"notImplemented"`
		Diagnostics    []struct {
			RuleID string `json:"ruleId"`
			File   string `json:"file"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if res.PageCount != 2 || res.ErrorCount != 2 || len(res.Diagnostics) != 2 {
		t.Errorf("unexpected result: %+v", res)
	}
	if res.Diagnostics[0].File != "blog/index.html" || res.Diagnostics[1].File != "index.html" {
		t.Errorf("diagnostics not sorted by file: %+v", res.Diagnostics)
	}
	if len(res.NotImplemented) != 1 || res.NotImplemented[0] != "seo/robots-txt" {
		t.Errorf("notImplemented = %v", res.NotImplemented)
	}
}

// TestBrokenSite checks that each implemented rule catches its problem in a
// real build: testdata/broken-site has one of each.
func TestBrokenSite(t *testing.T) {
	out, code := runOn(t, "testdata/broken-site", `{"extends": "recommended"}`, "--format", "json")
	if code != 1 {
		t.Fatalf("exit code %d, want 1\n%s", code, out)
	}
	var res struct {
		Diagnostics []struct {
			RuleID string `json:"ruleId"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	fired := map[string]bool{}
	for _, d := range res.Diagnostics {
		fired[d.RuleID] = true
	}
	for _, id := range []string{
		"accessibility/button-name", "accessibility/duplicate-id", "accessibility/form-label",
		"accessibility/html-lang", "accessibility/image-alt", "accessibility/link-name",
		"best-practices/charset", "best-practices/doctype", "best-practices/mixed-content",
		"performance/image-dimensions",
		"seo/broken-internal-links", "seo/canonical", "seo/document-title", "seo/duplicate-titles",
		"seo/meta-description",
	} {
		if !fired[id] {
			t.Errorf("%s did not report anything on the broken site", id)
		}
	}
}

func TestPlainFlag(t *testing.T) {
	cfg := `{"rules": {"performance/page-weight": ["error", {"maxBytes": 10}]}}`
	styled, _ := run(t, cfg)
	plain, _ := run(t, cfg, "--plain")
	if !strings.Contains(styled, "✖") {
		t.Errorf("styled output has no symbols:\n%s", styled)
	}
	if strings.ContainsAny(plain, "✖▲✔○") || strings.Contains(plain, "\x1b[") {
		t.Errorf("--plain output is styled:\n%s", plain)
	}

	out, err := exec.Command(binary, "rules", "--plain").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "\x1b[") {
		t.Errorf("rules --plain output has escape codes")
	}
}

func TestRulesCommand(t *testing.T) {
	out, err := exec.Command(binary, "rules").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"performance/page-weight", "accessibility/image-alt", "seo/robots-txt", "rules implemented"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("rules output missing %q", want)
		}
	}
}
