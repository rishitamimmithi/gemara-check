package main

import (
	"strings"
	"testing"
)

const (
	testdata   = "../../testdata/"
	testSchema = testdata + "schema-v1.6.0"
)

func TestExamplesCommand(t *testing.T) {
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
