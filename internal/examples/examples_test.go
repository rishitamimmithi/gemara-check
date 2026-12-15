package examples

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/encoding/yaml"

	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

const testdata = "../../testdata"

func loadSchema(t *testing.T) cue.Value {
	t.Helper()
	value, err := schema.Load(filepath.Join(testdata, "schema-v1.6.0"))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// checkFolder runs Check and returns the results by file name.
func checkFolder(t *testing.T, folder string) map[string]error {
	t.Helper()
	results, err := Check(loadSchema(t), folder)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]error{}
	for _, result := range results {
		byName[filepath.Base(result.File)] = result.Err
	}
	return byName
}

func TestValidFilesPass(t *testing.T) {
	for folder, count := range map[string]int{"good": 2, "issue-28-fixed": 3} {
		results := checkFolder(t, filepath.Join(testdata, folder))
		if len(results) != count {
			t.Errorf("%s: checked %d files, want %d", folder, len(results), count)
		}
		for file, err := range results {
			if err != nil {
				t.Errorf("%s/%s should pass, got: %v", folder, file, err)
			}
		}
	}
}

func TestInvalidFilesFail(t *testing.T) {
	tests := []struct{ folder, file, want string }{
		{"bad", "capability-missing-id.yaml", "capabilities.0.id: incomplete value string"},
		{"issue-28", "imports.yaml", "imports.policies.0.url: field not allowed"},
		{"issue-28", "risks.yaml", `mapping key "reference-id" already defined`},
		{"issue-28", "adherence.yaml", `conflicting values "Human" and "Team"`},
		{"issue-28", "adherence-enforcement.yaml", `conflicting values "Remediation" and "Remediate"`},
	}
	for _, test := range tests {
		err := checkFolder(t, filepath.Join(testdata, test.folder))[test.file]
		if err == nil {
			t.Errorf("%s/%s should fail, but it passed or was not checked", test.folder, test.file)
			continue
		}
		if got := errors.Details(err, nil); !strings.Contains(got, test.want) {
			t.Errorf("%s/%s: no error contains %q, got:\n%s", test.folder, test.file, test.want, got)
		}
	}
}

// DetectType rejects the repeated key in risks.yaml before the schema is used.
// This checks that the schema rejects the file too, as reported in #28.
func TestRepeatedKeyFailsSchema(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(testdata, "issue-28", "risks.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	err = yaml.Validate(data, loadSchema(t).LookupPath(cue.ParsePath("#Policy")))
	want := `conflicting values "RISK.001" and "GW-RISKS"`
	if got := errors.Details(err, nil); !strings.Contains(got, want) {
		t.Errorf("no error contains %q, got:\n%s", want, got)
	}
}

func TestTypeProblemsFail(t *testing.T) {
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"missing.yaml":    "title: No metadata here\n",
		"sub/unknown.yml": "metadata:\n  type: ShoppingList\n",
		"ignored.txt":     "not YAML\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	results := checkFolder(t, folder)
	if len(results) != 2 {
		t.Errorf("checked %d files, want only the 2 YAML files", len(results))
	}
	for file, want := range map[string]string{"missing.yaml": "metadata.type is missing", "unknown.yml": "ShoppingList"} {
		if err := results[file]; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want an error with %q, got: %v", file, want, err)
		}
	}
}

func TestMissingDefinitionFails(t *testing.T) {
	other := cuecontext.New().CompileString("#Other: {}")
	err := checkFile(other, filepath.Join(testdata, "good", "policy.yaml"))
	if err == nil || !strings.Contains(err.Error(), "no #Policy definition") {
		t.Errorf("want a missing definition error, got: %v", err)
	}
}

// Windows PowerShell 5.1 adds these three bytes when it saves UTF-8 text.
func TestByteOrderMarkPasses(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(testdata, "good", "policy.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "policy.yaml")
	if err := os.WriteFile(file, append([]byte("\xef\xbb\xbf"), data...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFile(loadSchema(t), file); err != nil {
		t.Errorf("should pass, got: %v", err)
	}
}

func TestFolderProblems(t *testing.T) {
	empty := t.TempDir()
	for _, folder := range []string{empty, filepath.Join(empty, "missing")} {
		if _, err := Check(loadSchema(t), folder); err == nil {
			t.Errorf("%s: expected an error, got none", folder)
		}
	}
}

// Every type go-gemara knows must have a definition with the same name.
func TestEveryTypeHasDefinition(t *testing.T) {
	names := []string{
		"AuditLog", "CapabilityCatalog", "ControlCatalog", "EnforcementLog",
		"EvaluationLog", "GuidanceCatalog", "Lexicon", "MappingDocument", "Policy",
		"PrincipleCatalog", "RiskCatalog", "ThreatCatalog", "VectorCatalog",
	}
	value := loadSchema(t)
	file := filepath.Join(t.TempDir(), "doc.yaml")
	for _, name := range names {
		if err := os.WriteFile(file, []byte("metadata:\n  type: "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// The file is incomplete, so it must fail on schema rules and not on its type.
		err := checkFile(value, file)
		if err == nil || strings.Contains(err.Error(), "metadata.type") || strings.Contains(err.Error(), "definition") {
			t.Errorf("%s: want a schema error, got: %v", name, err)
		}
	}
}
