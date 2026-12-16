package bench

import (
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/encoding/yaml"

	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

// A shape that is not valid would make its timing meaningless.
func TestShapesAreValid(t *testing.T) {
	value, err := schema.Load("../../testdata/schema-v1.6.0")
	if err != nil {
		t.Fatal(err)
	}
	// How many evidence items each shape has at size 3.
	evidence := map[string]int{
		"EvaluationLog with evidence":               6,
		"AuditLog with evidence":                    6,
		"EvaluationLog with one long evidence list": 3,
	}
	for _, shape := range Shapes {
		t.Run(shape.Name, func(t *testing.T) {
			document := shape.Document(3)
			if err := yaml.Validate(document, value.LookupPath(cue.ParsePath(shape.Definition))); err != nil {
				t.Errorf("not valid: %v", err)
			}
			if got := strings.Count(string(document), "- id: EV-"); got != evidence[shape.Name] {
				t.Errorf("%d evidence items, want %d", got, evidence[shape.Name])
			}
		})
	}
}
