// Package drift compares how the files in a folder validate against two
// versions of the Gemara schema.
package drift

import (
	"cuelang.org/go/cue"

	"github.com/rishitamimmithi/gemara-check/internal/examples"
)

// Status says what changed for one file between the two schemas.
type Status string

const (
	SamePass  Status = "SAME-PASS"
	SameFail  Status = "SAME-FAIL"
	Regressed Status = "REGRESSED" // passes on from, fails on to
	Fixed     Status = "FIXED"     // fails on from, passes on to
)

// Result is the outcome for one file. Err is the error from the second schema,
// and is nil when the file passes it.
type Result struct {
	File   string
	Status Status
	Err    error
}

// Compare validates every YAML file in folder against both schemas. The returned
// error means the check itself could not run.
func Compare(from, to cue.Value, folder string) ([]Result, error) {
	before, err := examples.Check(from, folder)
	if err != nil {
		return nil, err
	}
	after, err := examples.Check(to, folder)
	if err != nil {
		return nil, err
	}

	// Both checks read the same folder in alphabetical order, so the results
	// line up one to one.
	var results []Result
	for i, result := range after {
		results = append(results, Result{
			File:   result.File,
			Status: status(before[i].Err == nil, result.Err == nil),
			Err:    result.Err,
		})
	}
	return results, nil
}

// status names the change from the first result to the second.
func status(passedBefore, passedAfter bool) Status {
	switch {
	case passedBefore && passedAfter:
		return SamePass
	case passedBefore:
		return Regressed
	case passedAfter:
		return Fixed
	default:
		return SameFail
	}
}
