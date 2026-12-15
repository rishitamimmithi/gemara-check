package bench

import (
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue/cuecontext"

	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

func TestMeasure(t *testing.T) {
	value, err := schema.Load("../../testdata/schema-v1.6.0")
	if err != nil {
		t.Fatal(err)
	}
	timings, err := Measure(value, []int{1, 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(timings) != 2 || timings[0].Size != 1 || timings[1].Size != 3 {
		t.Fatalf("want timings for sizes 1 and 3, got %+v", timings)
	}
	for _, timing := range timings {
		// A very short run can measure as 0 on Windows, so 0 is allowed.
		if timing.Min > timing.Median || timing.Median > timing.Max || timing.Max == 0 {
			t.Errorf("times are not in order: %+v", timing)
		}
	}
}

// A document that fails would be timed for the wrong work, so it must stop.
func TestMeasureStopsOnInvalidDocument(t *testing.T) {
	strict := cuecontext.New().CompileString(`#EvaluationLog: {result: "Failed", ...}`)
	if _, err := Measure(strict, []int{1}); err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Errorf("want a 'not valid' error, got: %v", err)
	}
	empty := cuecontext.New().CompileString(`#Other: {}`)
	if _, err := Measure(empty, []int{1}); err == nil || !strings.Contains(err.Error(), "#EvaluationLog") {
		t.Errorf("want a missing definition error, got: %v", err)
	}
}

func TestSummarize(t *testing.T) {
	got := summarize(7, []time.Duration{50, 10, 40, 20, 30})
	if want := (Timing{Size: 7, Min: 10, Median: 30, Max: 50}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestEvaluationLogSize(t *testing.T) {
	document := string(evaluationLog(4))
	if got := strings.Count(document, "requirement:"); got != 4 {
		t.Errorf("%d assessments, want 4", got)
	}
	if got := strings.Count(document, "- id: EV-"); got != 8 {
		t.Errorf("%d evidence items, want 8", got)
	}
}
