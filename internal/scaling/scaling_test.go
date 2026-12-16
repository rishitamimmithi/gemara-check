package scaling

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rishitamimmithi/gemara-check/internal/bench"
	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

const testdata = "../../testdata/"

// The times are made up, so the result is the same on every computer.
func TestMedian(t *testing.T) {
	tests := []struct {
		name  string
		times []time.Duration
		want  Timing
	}{
		{"middle of three", []time.Duration{30, 10, 20}, Timing{Time: 20, Runs: 3}},
		{"slow first run is enough", []time.Duration{Slow + 1}, Timing{Time: Slow + 1, Runs: 1}},
		{"exactly the limit is not slow", []time.Duration{Slow, 1, 2}, Timing{Time: 2, Runs: 3}},
		{"slow later run does not stop", []time.Duration{1, Slow + 1, 2}, Timing{Time: 2, Runs: 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			got, err := median(func() (time.Duration, error) {
				calls++
				return test.times[calls-1], nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want || calls != test.want.Runs {
				t.Errorf("got %+v after %d calls, want %+v", got, calls, test.want)
			}
		})
	}
}

func TestMedianStopsOnError(t *testing.T) {
	_, err := median(func() (time.Duration, error) { return 0, errors.New("broken") })
	if err == nil {
		t.Error("expected an error, got none")
	}
}

func TestRatio(t *testing.T) {
	result := Result{Small: Timing{Time: 2 * time.Second}, Large: Timing{Time: 7 * time.Second}}
	if got := result.Ratio(); got != 3.5 {
		t.Errorf("got %v, want 3.5", got)
	}
}

func TestMeasure(t *testing.T) {
	tests := []struct {
		name, schema string
		want         string // part of the error, empty for success
	}{
		{"real schema", "schema-v1.6.0", ""},
		{"schema without the definition", "drift/to", "no #EvaluationLog definition"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := schema.Load(testdata + test.schema)
			if err != nil {
				t.Fatal(err)
			}
			// Windows can measure a much smaller document as 0 ms.
			result, err := Measure(value, bench.Shapes[0], 100, 101)
			if test.want != "" {
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Errorf("want an error with %q, got: %v", test.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.Small.Runs != Runs || result.Large.Runs != Runs || result.Ratio() <= 0 {
				t.Errorf("unexpected result: %+v", result)
			}
		})
	}
}
