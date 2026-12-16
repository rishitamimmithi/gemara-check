// Package scaling compares validation time at two document sizes, to find
// shapes where the time grows much faster than the document.
package scaling

import (
	"fmt"
	"slices"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/encoding/yaml"

	"github.com/rishitamimmithi/gemara-check/internal/bench"
)

const (
	// Runs is how many times each size is timed.
	Runs = 3
	// Slow is the time after which one run is enough.
	Slow = 20 * time.Second
)

// Timing is the time for one size, and how many runs it came from.
type Timing struct {
	Time time.Duration
	Runs int
}

// Result holds both timings for one shape.
type Result struct {
	Shape        bench.Shape
	Small, Large Timing
}

// Ratio is how many times longer the large document took.
func (r Result) Ratio() float64 {
	return float64(r.Large.Time) / float64(r.Small.Time)
}

// Measure times one shape at both sizes. Building the schema and the documents
// is not part of the time.
func Measure(schema cue.Value, shape bench.Shape, small, large int) (Result, error) {
	definition := schema.LookupPath(cue.ParsePath(shape.Definition))
	if !definition.Exists() {
		return Result{}, fmt.Errorf("the schema has no %s definition", shape.Definition)
	}
	// CUE does some work only the first time a definition is used. This run
	// keeps that work out of the first timing.
	if err := yaml.Validate(shape.Document(1), definition); err != nil {
		return Result{}, fmt.Errorf("the %s test document is not valid: %w", shape.Name, err)
	}

	result := Result{Shape: shape}
	for _, step := range []struct {
		size   int
		timing *Timing
	}{{small, &result.Small}, {large, &result.Large}} {
		document := shape.Document(step.size)
		timing, err := median(func() (time.Duration, error) {
			start := time.Now()
			err := yaml.Validate(document, definition)
			return time.Since(start), err
		})
		if err != nil {
			return Result{}, fmt.Errorf("the %s test document with %d %s is not valid: %w",
				shape.Name, step.size, shape.Items, err)
		}
		*step.timing = timing
	}
	// A very short run can measure as 0 on Windows, and nothing can be divided by 0.
	if result.Small.Time <= 0 {
		return Result{}, fmt.Errorf("%d %s is too quick to time, use a larger --small", small, shape.Items)
	}
	return result, nil
}

// median calls measure Runs times and returns the middle time. A slow first run
// is returned alone, so a slow schema does not take three times as long.
func median(measure func() (time.Duration, error)) (Timing, error) {
	var times []time.Duration
	for len(times) < Runs {
		took, err := measure()
		if err != nil {
			return Timing{}, err
		}
		times = append(times, took)
		if len(times) == 1 && took > Slow {
			break
		}
	}
	slices.Sort(times)
	return Timing{Time: times[len(times)/2], Runs: len(times)}, nil
}
