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

// run executes weblinter in a temp dir containing the given weblinter.json
// (none if config is empty) and returns stdout and the exit code.
func run(t *testing.T, config string, args ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, "weblinter.json"), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fixture, err := filepath.Abs("testdata/fixture-site")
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
		{"unimplemented rule is skipped", `{"rules": {"seo/document-title": "error"}}`, nil, 0},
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
	out, code := run(t, `{"rules": {"performance/page-weight": ["error", {"maxBytes": 10}], "seo/canonical": "warn"}}`,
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
	if len(res.NotImplemented) != 1 || res.NotImplemented[0] != "seo/canonical" {
		t.Errorf("notImplemented = %v", res.NotImplemented)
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
