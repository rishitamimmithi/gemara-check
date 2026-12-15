package coverage

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
)

const sampleRepo = "../../testdata/coverage-repo"

// The expected outcomes were worked out by hand from the sample repo.
func TestRunSampleRepo(t *testing.T) {
	want := map[string]Outcome{
		"optional title: =~\"^[A-Z]\"":       Survived, // no fixture leaves title out
		"drop-regex =~\"^[A-Z]\"":            Killed,   // bad-note-title
		"optional level: \"low\" | \"high\"": Survived,
		"open-enum \"low\" | \"high\"":       Survived, // no fixture has a wrong level
		"optional size: >=1":                 Survived,
		"drop-bound >=1":                     Killed, // bad-note-size
		"optional tags: [string, ...string]": Survived,
		"allow-empty [string, ...string]":    Killed, // bad-note-no-tags
		"drop-hidden _firstTag: list.Contains([\"home\", \"work\"], tags[0]) & true": Survived,
		"optional names: [...string]": Survived, // no fixture uses #Box
		"drop-rule for i, name in names { \"_check\\(i)\": or(_allowed) & name }": Invalid, // leaves _allowed unused
	}

	report, err := Run(sampleRepo, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if report.Fixtures != 4 {
		t.Errorf("ran %d fixtures, want 4", report.Fixtures)
	}
	if len(report.Results) != len(want) {
		t.Errorf("made %d changes, want %d", len(report.Results), len(want))
	}
	for _, result := range report.Results {
		name := result.Kind + " " + result.Text
		outcome, listed := want[name]
		if !listed {
			t.Errorf("unexpected change: %s", name)
		} else if result.Outcome != outcome {
			t.Errorf("%s: outcome %d, want %d (%v)", name, result.Outcome, outcome, result.Err)
		}
	}
}

// Each kind of change must produce the looser rule it promises.
func TestApplyChange(t *testing.T) {
	tests := []struct{ kind, before, after string }{
		{"optional", `#A: {x: int}`, `#A: {x?: int}`},
		{"drop-hidden", `#A: {_x: 1}`, `#A: {_x: (1) | _}`},
		{"drop-regex", `#A: =~"a"`, `#A: string`},
		{"drop-bound", `#A: <=3`, `#A: number`},
		{"open-enum", `#A: "a" | "b" | "c"`, `#A: string`},
		{"allow-empty", `#A: [int, ...int]`, `#A: [...int]`},
		{"drop-rule", "import \"list\"\n#A: {if true {y: list.Max([1])}}", `#A: {}`},
	}
	for _, test := range tests {
		file, err := parser.ParseFile("a.cue", "package a\n"+test.before, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files := []*ast.File{file}
		target := -1
		for i, change := range listChanges(files) {
			if change.Kind == test.kind {
				target = i
			}
		}
		if target == -1 {
			t.Errorf("%s: no such change found in %s", test.kind, test.before)
			continue
		}
		if _, err := applyChange(files, target); err != nil {
			t.Fatal(err)
		}
		want, err := parser.ParseFile("a.cue", "package a\n"+test.after, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		// The formatter may add spaces, for example "( 1)", so ignore them.
		got := strings.ReplaceAll(shortText(file), " ", "")
		if want := strings.ReplaceAll(shortText(want), " ", ""); got != want {
			t.Errorf("%s: got %s, want %s", test.kind, got, want)
		}
	}
}

// A fixture that is already wrong must stop the run, or every change would
// look killed.
func TestRunStopsOnWrongFixture(t *testing.T) {
	repo := t.TempDir()
	if err := os.CopyFS(repo, os.DirFS(sampleRepo)); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(repo, "test", "test-data", "good-note.yaml")
	if err := os.WriteFile(good, []byte("title: no capital\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(repo, io.Discard); err == nil || !strings.Contains(err.Error(), "good-note.yaml") {
		t.Errorf("want an error naming good-note.yaml, got: %v", err)
	}
}

func TestRunNeedsFixtureList(t *testing.T) {
	if _, err := Run("../../testdata/schema-v1.6.0", io.Discard); err == nil {
		t.Error("expected an error for a repo without fixtures.yaml, got none")
	}
}

func TestMarkdown(t *testing.T) {
	report := Report{Fixtures: 2, Results: []Result{
		{Change: Change{Kind: "optional", File: "a.cue", Line: 3, Text: "x: int"}, Outcome: Survived},
		{Change: Change{Kind: "drop-rule", File: "a.cue", Line: 5, Text: "if x {}"}, Outcome: Invalid},
		{Change: Change{Kind: "optional", File: "b.cue", Line: 7, Text: "y: int"}, Outcome: Killed},
	}}
	got := report.Markdown()
	for _, want := range []string{
		"runs 2 fixtures",
		"| a.cue | 2 | 0 | 1 | 1 |\n",
		"| b.cue | 1 | 1 | 0 | 0 |\n",
		"| Total | 3 | 1 | 1 | 1 |\n",
		"## a.cue\n\n### Survived\n\n- line 3, optional: `x: int`\n\n### Invalid\n\n- line 5, drop-rule: `if x {}`\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report does not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "## b.cue") {
		t.Error("b.cue has nothing to list, so it should have no section")
	}
}
