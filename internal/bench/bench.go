// Package bench times how long it takes to validate EvaluationLogs of
// different sizes.
package bench

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/encoding/yaml"
)

// Runs is how many times each size is timed.
const Runs = 5

// Timing holds the fastest, middle and slowest run for one size.
type Timing struct {
	Size             int
	Min, Median, Max time.Duration
}

// Measure times validation against #EvaluationLog for each size. Building the
// schema and the document is not part of the time.
func Measure(schema cue.Value, sizes []int) ([]Timing, error) {
	definition := schema.LookupPath(cue.ParsePath("#EvaluationLog"))
	if !definition.Exists() {
		return nil, fmt.Errorf("the schema has no #EvaluationLog definition")
	}
	// CUE does some work only the first time a definition is used. This run
	// keeps that work out of the first timing.
	if err := yaml.Validate(evaluationLog(1), definition); err != nil {
		return nil, fmt.Errorf("the test document is not valid: %w", err)
	}

	var timings []Timing
	for _, size := range sizes {
		document := evaluationLog(size)
		var durations []time.Duration
		for range Runs {
			start := time.Now()
			err := yaml.Validate(document, definition)
			durations = append(durations, time.Since(start))
			if err != nil {
				return nil, fmt.Errorf("the test document with %d assessments is not valid: %w", size, err)
			}
		}
		timings = append(timings, summarize(size, durations))
	}
	return timings, nil
}

// summarize picks the fastest, middle and slowest duration.
func summarize(size int, durations []time.Duration) Timing {
	slices.Sort(durations)
	return Timing{
		Size:   size,
		Min:    durations[0],
		Median: durations[len(durations)/2],
		Max:    durations[len(durations)-1],
	}
}

// evaluationLog returns a valid EvaluationLog with one evaluation that has the
// given number of assessments. Each assessment has two evidence items, and
// every evidence id is different.
func evaluationLog(assessments int) []byte {
	var out strings.Builder
	out.WriteString(`metadata:
  id: BENCH
  type: EvaluationLog
  gemara-version: "1.6.0"
  version: 1.0.0
  description: Made-up log for timing
  author:
    id: bench
    name: Bench
    type: Software
  mapping-references:
    - id: CONTROLS
      title: Example controls
      version: 1.0.0
    - id: API
      title: Example API
      version: 1.0.0
result: Passed
target:
  id: repo
  name: Example repository
  type: Software
evaluations:
  - name: Example control
    control:
      reference-id: CONTROLS
      entry-id: C01
    result: Passed
    message: All assessments passed
    assessment-logs:
`)
	for i := range assessments {
		fmt.Fprintf(&out, `      - requirement:
          reference-id: CONTROLS
          entry-id: C01.TR%[1]d
        description: Check setting %[1]d
        result: Passed
        message: Setting %[1]d is right
        applicability: [Production]
        steps: [read the setting]
        start: 2026-01-01T00:00:00Z
        evidence:
          - id: EV-%[1]d-A
            type: api-response
            collected-at: 2026-01-01T00:00:00Z
            source:
              reference-id: API
          - id: EV-%[1]d-B
            type: api-response
            collected-at: 2026-01-01T00:00:00Z
            source:
              reference-id: API
`, i)
	}
	return []byte(out.String())
}
