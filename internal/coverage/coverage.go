// Package coverage finds schema rules that no fixture test protects. It loosens
// one rule at a time and checks whether any fixture notices.
package coverage

import (
	"fmt"
	"io"

	"cuelang.org/go/cue"

	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

// Outcome says what happened after one change.
type Outcome int

const (
	Survived Outcome = iota // every fixture still behaved as listed
	Killed                  // at least one fixture noticed the change
	Invalid                 // the changed schema does not compile
)

// Result is one change and its outcome.
type Result struct {
	Change
	Outcome Outcome
	Err     error // why the schema does not compile, for Invalid only
}

// Report is the result of a full run.
type Report struct {
	Fixtures int
	Results  []Result
}

// Count returns how many results have the given outcome.
func (r Report) Count(outcome Outcome) int {
	count := 0
	for _, result := range r.Results {
		if result.Outcome == outcome {
			count++
		}
	}
	return count
}

// Run tries every change on the schema in repo. All changes happen in memory,
// so the files in repo stay as they are. Progress messages go to progress.
func Run(repo string, progress io.Writer) (Report, error) {
	fixtures, err := readFixtures(repo)
	if err != nil {
		return Report{}, err
	}

	// The results only mean something if every fixture behaves before any change.
	original, err := schema.Load(repo)
	if err != nil {
		return Report{}, err
	}
	for _, f := range fixtures {
		if !original.LookupPath(cue.ParsePath(f.definition)).Exists() {
			return Report{}, fmt.Errorf("fixture %s: the schema has no %s definition", f.file, f.definition)
		}
		if !f.behaves(original) {
			return Report{}, fmt.Errorf("fixture %s does not give its listed result on the unchanged schema", f.file)
		}
	}

	files, err := schema.Files(repo)
	if err != nil {
		return Report{}, err
	}
	changes := listChanges(files)
	if len(changes) == 0 {
		return Report{}, fmt.Errorf("found no rules to change in %s", repo)
	}
	report := Report{Fixtures: len(fixtures)}
	for i, change := range changes {
		outcome, err := try(repo, fixtures, i)
		report.Results = append(report.Results, Result{Change: change, Outcome: outcome, Err: err})
		if (i+1)%50 == 0 || i+1 == len(changes) {
			fmt.Fprintf(progress, "checked %d of %d changes\n", i+1, len(changes))
		}
	}
	return report, nil
}

// try applies change number i and runs the fixtures until one notices. The
// error is set only when the outcome is Invalid.
func try(repo string, fixtures []fixture, i int) (Outcome, error) {
	// Parse again each time, because applying a change edits the syntax tree.
	files, err := schema.Files(repo)
	if err != nil {
		return Invalid, err
	}
	changed, err := applyChange(files, i)
	if err != nil {
		return Invalid, err
	}
	value, err := schema.LoadChanged(repo, changed)
	if err != nil {
		return Invalid, err
	}
	for _, f := range fixtures {
		if !f.behaves(value) {
			return Killed, nil
		}
	}
	return Survived, nil
}
