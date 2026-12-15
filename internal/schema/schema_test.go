package schema

import (
	"os"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"
)

// writeSchema creates a temporary CUE module holding one schema file and
// returns its folder. Go deletes the folder when the test ends.
func writeSchema(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"cue.mod/module.cue": "module: \"example.com/test@v1\"\nlanguage: version: \"v0.15.1\"\n",
		"schema.cue":         content,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadFindsDefinition(t *testing.T) {
	dir := writeSchema(t, "package test\n\n#Policy: title: string\n")

	value, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !value.LookupPath(cue.ParsePath("#Policy")).Exists() {
		t.Error("#Policy is missing from the loaded schema")
	}
}

func TestLoadMissingFolder(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected an error for a missing folder, got none")
	}
}

func TestLoadBrokenSchema(t *testing.T) {
	dir := writeSchema(t, "package test\n\n#Policy: title: noSuchType\n")

	if _, err := Load(dir); err == nil {
		t.Error("expected an error for a broken schema, got none")
	}
}
