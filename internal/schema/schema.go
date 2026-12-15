// Package schema loads the Gemara CUE schema from a local folder.
package schema

import (
	"fmt"
	"path/filepath"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// Load reads the CUE package in dir and builds it into one value.
// Definitions such as #Policy can then be looked up in that value.
func Load(dir string) (cue.Value, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return cue.Value{}, fmt.Errorf("find schema folder %s: %w", dir, err)
	}

	// "." means the package in absDir, so this returns exactly one instance.
	instance := load.Instances([]string{"."}, &load.Config{Dir: absDir})[0]
	if instance.Err != nil {
		return cue.Value{}, fmt.Errorf("load schema from %s: %w", dir, instance.Err)
	}

	value := cuecontext.New().BuildInstance(instance)
	if err := value.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("build schema from %s: %w", dir, err)
	}
	return value, nil
}
