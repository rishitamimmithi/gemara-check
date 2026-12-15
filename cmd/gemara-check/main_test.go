package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testdata   = "../../testdata/"
	testSchema = testdata + "schema-v1.6.0"
)

func TestCommands(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"good", []string{"examples", testdata + "good", "--schema", testSchema}, exitOK, "PASS "},
		{"flag first", []string{"examples", "--schema", testSchema, testdata + "good"}, exitOK, "PASS "},
		{"bad", []string{"examples", testdata + "bad", "--schema", testSchema}, exitFail, "capabilities.0.id: incomplete value string"},
		{"issue 28", []string{"examples", testdata + "issue-28", "--schema", testSchema}, exitFail, "imports.policies.0.url: field not allowed"},
		{"no schema flag", []string{"examples", testdata + "good"}, exitError, "--schema is required"},
		{"no folder", []string{"examples", "--schema", testSchema}, exitError, "missing folder"},
		{"extra argument", []string{"examples", "one", "two", "--schema", testSchema}, exitError, `unexpected argument "two"`},
		{"missing schema folder", []string{"examples", testdata + "good", "--schema", "nowhere"}, exitError, "load schema from nowhere"},
		{"coverage", []string{"coverage", testdata + "coverage-repo"}, exitOK, "| Total | 11 | 3 | 1 | 7 |"},
		{"coverage without fixtures", []string{"coverage", testSchema}, exitError, "read fixture list"},
		{"bench", []string{"bench", testSchema, "--compare", testSchema, "--sizes", "1, 2"}, exitOK, "| " + testSchema + " | 2 | "},
		{"bench without compare", []string{"bench", testSchema}, exitError, "--compare is required"},
		{"bench bad size", []string{"bench", testSchema, "--compare", testSchema, "--sizes", "1,big"}, exitError, `"big" is not a whole number`},
		{"no command", nil, exitError, "Usage:"},
		{"unknown command", []string{"dance"}, exitError, `unknown command "dance"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output strings.Builder
			code := run(test.args, &output, &output)
			if code != test.code {
				t.Errorf("exit code %d, want %d", code, test.code)
			}
			if !strings.Contains(output.String(), test.want) {
				t.Errorf("output does not contain %q:\n%s", test.want, output.String())
			}
		})
	}
}

func TestCoverageOutputFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "report.md")
	var output strings.Builder
	code := run([]string{"coverage", testdata + "coverage-repo", "--output", file}, &output, &output)
	if code != exitOK {
		t.Fatalf("exit code %d, want %d:\n%s", code, exitOK, output.String())
	}
	if want := "11 changes: 3 killed, 1 invalid, 7 survived"; !strings.Contains(output.String(), want) {
		t.Errorf("output does not contain %q:\n%s", want, output.String())
	}
	report, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(report), "# Schema coverage report") {
		t.Errorf("unexpected report:\n%s", report)
	}
}
