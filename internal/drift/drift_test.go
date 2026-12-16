package drift

import (
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"

	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

const testdata = "../../testdata/"

func loadSchema(t *testing.T, folder string) cue.Value {
	t.Helper()
	value, err := schema.Load(testdata + folder)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name             string
		from, to, folder string
		want             map[string]Status
	}{
		{
			name: "all four answers",
			from: "drift/from", to: "drift/to", folder: "drift/examples",
			want: map[string]Status{
				"fixed.yaml":     Fixed,
				"regressed.yaml": Regressed,
				"same-fail.yaml": SameFail,
				"same-pass.yaml": SamePass,
			},
		},
		{
			name: "failing files on one schema",
			from: "schema-v1.6.0", to: "schema-v1.6.0", folder: "issue-28",
			want: map[string]Status{
				"adherence-enforcement.yaml": SameFail,
				"adherence.yaml":             SameFail,
				"imports.yaml":               SameFail,
				"risks.yaml":                 SameFail,
			},
		},
		{
			name: "passing files on one schema",
			from: "schema-v1.6.0", to: "schema-v1.6.0", folder: "issue-28-fixed",
			want: map[string]Status{
				"adherence.yaml": SamePass,
				"imports.yaml":   SamePass,
				"risks.yaml":     SamePass,
			},
		},
		{
			// The tiny schema needs a size field, which these files do not have.
			name: "files that only the first schema accepts",
			from: "schema-v1.6.0", to: "drift/to", folder: "issue-28-fixed",
			want: map[string]Status{
				"adherence.yaml": Regressed,
				"imports.yaml":   Regressed,
				"risks.yaml":     Regressed,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results, err := Compare(loadSchema(t, test.from), loadSchema(t, test.to), testdata+test.folder)
			if err != nil {
				t.Fatal(err)
			}
			if len(results) != len(test.want) {
				t.Fatalf("checked %d files, want %d", len(results), len(test.want))
			}
			for _, result := range results {
				name := filepath.Base(result.File)
				if result.Status != test.want[name] {
					t.Errorf("%s: got %s, want %s", name, result.Status, test.want[name])
				}
				failsNow := result.Status == Regressed || result.Status == SameFail
				if failsNow != (result.Err != nil) {
					t.Errorf("%s: status %s with error %v", name, result.Status, result.Err)
				}
			}
		})
	}
}

func TestCompareFolderProblem(t *testing.T) {
	value := loadSchema(t, "drift/from")
	if _, err := Compare(value, value, t.TempDir()); err == nil {
		t.Error("expected an error for an empty folder, got none")
	}
}
