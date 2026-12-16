package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
		{"bench size zero", []string{"bench", testSchema, "--compare", testSchema, "--sizes", "0"}, exitError, `"0" is not a whole number`},
		{"bench uses second schema", []string{"bench", testSchema, "--compare", testdata + "coverage-repo", "--sizes", "1"}, exitError, "coverage-repo: the schema has no #EvaluationLog"},
		{"bench missing second schema", []string{"bench", testSchema, "--compare", "nowhere"}, exitError, "load schema from nowhere"},
		{"report file cannot be written", []string{"coverage", testdata + "coverage-repo", "--output", "nowhere/report.md"}, exitError, "| Total | 11 | 3 | 1 | 7 |"},
		{"drift without regression", []string{"drift", testdata + "issue-28", "--from", testSchema, "--to", testSchema}, exitOK, "SAME-FAIL "},
		{"drift same pass", []string{"drift", testdata + "issue-28-fixed", "--from", testSchema, "--to", testSchema}, exitOK, "SAME-PASS "},
		{"drift regression", []string{"drift", testdata + "drift/examples", "--from", testdata + "drift/from", "--to", testdata + "drift/to"}, exitFail, "#Policy.size: invalid value 2"},
		{"drift fixed", []string{"drift", testdata + "drift/examples", "--from", testdata + "drift/from", "--to", testdata + "drift/to"}, exitFail, "FIXED "},
		{"drift without to", []string{"drift", testdata + "good", "--from", testSchema}, exitError, "--from and --to are required"},
		{"drift missing schema", []string{"drift", testdata + "good", "--from", testSchema, "--to", "nowhere"}, exitError, "load schema from nowhere"},
		// The thresholds are far from any real ratio, so the exit code is the same on every computer.
		// Size 100 takes tens of milliseconds. Windows can measure a much smaller document as 0 ms.
		{"scaling under threshold", []string{"scaling", testSchema, "--small", "100", "--large", "101", "--threshold", "1e9"}, exitOK, "| AuditLog with evidence | "},
		{"scaling long list", []string{"scaling", testSchema, "--small", "100", "--large", "101", "--threshold", "1e9"}, exitOK, "| EvaluationLog with one long evidence list | "},
		{"scaling above threshold", []string{"scaling", testSchema, "--small", "100", "--large", "101", "--threshold", "1e-9"}, exitFail, "above threshold"},
		{"scaling caveat", []string{"scaling", testSchema, "--small", "100", "--large", "101", "--threshold", "1e9"}, exitOK, "timings come from one machine"},
		{"scaling sizes in the wrong order", []string{"scaling", testSchema, "--small", "10", "--large", "5"}, exitError, "--large must be above --small"},
		{"scaling size zero", []string{"scaling", testSchema, "--small", "0"}, exitError, "--small must be above 0"},
		{"scaling threshold zero", []string{"scaling", testSchema, "--threshold", "0"}, exitError, "--threshold must be above 0"},
		{"scaling missing definition", []string{"scaling", testdata + "drift/to"}, exitError, "no #EvaluationLog definition"},
		{"help", []string{"--help"}, exitOK, "Usage:"},
		{"command help", []string{"examples", "--help"}, exitOK, "-schema"},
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

func TestMilliseconds(t *testing.T) {
	if got := ms(1500 * time.Microsecond); got != "1.5 ms" {
		t.Errorf("got %q, want %q", got, "1.5 ms")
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
