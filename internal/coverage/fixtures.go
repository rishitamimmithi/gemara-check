package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/encoding/yaml"
)

// manifest is the file that lists the fixtures, relative to the repo.
const manifest = "test/test-data/fixtures.yaml"

// fixture is one test document and the result it should give.
type fixture struct {
	file       string
	definition string
	valid      bool
	wantError  string // part of the expected error when valid is false
	data       []byte
}

// readFixtures reads the manifest and every document it lists.
func readFixtures(repo string) ([]fixture, error) {
	data, err := os.ReadFile(filepath.Join(repo, manifest))
	if err != nil {
		return nil, fmt.Errorf("read fixture list: %w", err)
	}
	file, err := yaml.Extract(manifest, data)
	if err != nil {
		return nil, fmt.Errorf("parse fixture list: %w", err)
	}
	var list struct {
		Fixtures []struct {
			Files      []string `json:"files"`
			Definition string   `json:"definition"`
			Schema     struct {
				Expect   string `json:"expect"`
				CueError string `json:"cue-error"`
			} `json:"schema"`
		} `json:"fixtures"`
	}
	if err := cuecontext.New().BuildFile(file).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode fixture list: %w", err)
	}

	var fixtures []fixture
	for _, row := range list.Fixtures {
		if len(row.Files) != 1 {
			return nil, fmt.Errorf("fixture %v: want exactly one file per row", row.Files)
		}
		if row.Schema.Expect != "ok" && row.Schema.Expect != "invalid" {
			return nil, fmt.Errorf("fixture %s: unknown expect value %q", row.Files[0], row.Schema.Expect)
		}
		if row.Schema.Expect == "invalid" && row.Schema.CueError == "" {
			return nil, fmt.Errorf("fixture %s: an invalid fixture needs a cue-error", row.Files[0])
		}
		data, err := os.ReadFile(filepath.Join(repo, row.Files[0]))
		if err != nil {
			return nil, fmt.Errorf("read fixture: %w", err)
		}
		fixtures = append(fixtures, fixture{
			file:       row.Files[0],
			definition: row.Definition,
			valid:      row.Schema.Expect == "ok",
			wantError:  row.Schema.CueError,
			data:       data,
		})
	}
	if len(fixtures) == 0 {
		return nil, fmt.Errorf("no fixtures listed in %s", manifest)
	}
	return fixtures, nil
}

// behaves reports whether the fixture gives its expected result on schema.
// JSON fixtures work too, because JSON is also valid YAML.
func (f fixture) behaves(schema cue.Value) bool {
	err := yaml.Validate(f.data, schema.LookupPath(cue.ParsePath(f.definition)))
	if f.valid {
		return err == nil
	}
	for _, e := range errors.Errors(err) {
		if strings.Contains(e.Error(), f.wantError) {
			return true
		}
	}
	return false
}
