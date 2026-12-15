// Package examples validates every YAML file in a folder against the Gemara
// schema.
package examples

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/encoding/yaml"
	"github.com/gemaraproj/go-gemara"
)

// Result is the outcome for one file. Err is nil when the file is valid.
type Result struct {
	File string
	Err  error
}

// Check validates every YAML file in folder and its subfolders. The returned
// error means the check itself could not run. A file that does not match the
// schema is reported in its Result instead.
func Check(schema cue.Value, folder string) ([]Result, error) {
	files, err := findYAML(folder)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no YAML files found in %s", folder)
	}

	var results []Result
	for _, file := range files {
		results = append(results, Result{File: file, Err: checkFile(schema, file)})
	}
	return results, nil
}

// findYAML lists the .yaml and .yml files in folder in alphabetical order.
func findYAML(folder string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !entry.IsDir() && (ext == ".yaml" || ext == ".yml") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list files in %s: %w", folder, err)
	}
	return files, nil
}

// checkFile validates one file against the definition for its metadata.type.
func checkFile(schema cue.Value, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	// Windows PowerShell can save a hidden mark at the start of a UTF-8 file.
	// DetectType does not find the type after it, so remove it.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))

	artifactType, err := gemara.DetectType(data)
	if err != nil {
		return err
	}
	// DetectType gives no error when the field is absent.
	if artifactType == gemara.InvalidArtifact {
		return fmt.Errorf("metadata.type is missing")
	}

	name := "#" + artifactType.String()
	definition := schema.LookupPath(cue.ParsePath(name))
	if !definition.Exists() {
		return fmt.Errorf("the schema has no %s definition", name)
	}
	return yaml.Validate(data, definition)
}
