// Package schema loads the Gemara CUE schema from a local folder.
package schema

import (
	"fmt"
	"path/filepath"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// Load reads the CUE package in dir and builds it into one value.
// Definitions such as #Policy can then be looked up in that value.
func Load(dir string) (cue.Value, error) {
	return LoadChanged(dir, nil)
}

// LoadChanged is like Load, but uses the content in changed in place of the
// files on disk. The keys are absolute file paths. Nothing is written to disk.
func LoadChanged(dir string, changed map[string]load.Source) (cue.Value, error) {
	instance, err := read(dir, changed)
	if err != nil {
		return cue.Value{}, err
	}
	value := cuecontext.New().BuildInstance(instance)
	if err := value.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("build schema from %s: %w", dir, err)
	}
	return value, nil
}

// Files returns the parsed CUE files in dir. Each call parses them again, so
// the caller may change the result.
func Files(dir string) ([]*ast.File, error) {
	instance, err := read(dir, nil)
	if err != nil {
		return nil, err
	}
	return instance.Files, nil
}

// read finds and parses the CUE package in dir.
func read(dir string, changed map[string]load.Source) (*build.Instance, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("find schema folder %s: %w", dir, err)
	}
	// "." means the package in absDir, so this returns exactly one instance.
	instance := load.Instances([]string{"."}, &load.Config{Dir: absDir, Overlay: changed})[0]
	if instance.Err != nil {
		return nil, fmt.Errorf("load schema from %s: %w", dir, instance.Err)
	}
	return instance, nil
}
