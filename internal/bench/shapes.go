package bench

import (
	"fmt"
	"strings"
)

// Shape is one kind of made-up document that can be built at any size.
type Shape struct {
	Name       string
	Definition string // the schema definition it must match
	Items      string // what the size counts
	Document   func(size int) []byte
}

// Shapes lists every document shape. bench itself times only the first one.
var Shapes = []Shape{
	{Name: "EvaluationLog with evidence", Definition: "#EvaluationLog", Items: "assessments", Document: evaluationLog},
	{Name: "AuditLog with evidence", Definition: "#AuditLog", Items: "results", Document: auditLog},
}

// auditLog returns a valid AuditLog with the given number of results. Each
// result has two evidence items, and every id is different.
func auditLog(results int) []byte {
	var out strings.Builder
	out.WriteString(`metadata:
  id: BENCH
  type: AuditLog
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
summary: Made-up audit
target:
  id: repo
  name: Example repository
  type: Software
criteria:
  - reference-id: CONTROLS
results:
`)
	for i := range results {
		fmt.Fprintf(&out, `  - id: R-%[1]d
    title: Result %[1]d
    type: Observation
    description: Setting %[1]d was checked
    criteria-reference:
      reference-id: CONTROLS
      entries:
        - reference-id: C01.TR%[1]d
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
