package coverage

import (
	"fmt"
	"strings"
)

// Markdown writes the report as a Markdown document grouped by schema file.
func (r Report) Markdown() string {
	// Group the results, keeping the files in the order they were checked.
	var files []string
	byFile := map[string]Report{}
	for _, result := range r.Results {
		group, seen := byFile[result.File]
		if !seen {
			files = append(files, result.File)
		}
		group.Results = append(group.Results, result)
		byFile[result.File] = group
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# Schema coverage report\n\n")
	fmt.Fprintf(&out, "Each change loosens one schema rule, then runs %d fixtures.\n\n", r.Fixtures)
	fmt.Fprintf(&out, "- Killed: a fixture noticed the change.\n")
	fmt.Fprintf(&out, "- Survived: no fixture noticed. This can be a missing test, or a change that makes no difference.\n")
	fmt.Fprintf(&out, "- Invalid: the changed schema does not compile, so this says nothing about the tests.\n\n")

	fmt.Fprintf(&out, "| File | Changes | Killed | Invalid | Survived |\n|---|---|---|---|---|\n")
	for _, file := range files {
		writeRow(&out, file, byFile[file])
	}
	writeRow(&out, "Total", r)

	for _, file := range files {
		group := byFile[file]
		if group.Count(Survived)+group.Count(Invalid) == 0 {
			continue
		}
		fmt.Fprintf(&out, "\n## %s\n", file)
		writeList(&out, "Survived", group, Survived)
		writeList(&out, "Invalid", group, Invalid)
	}
	return out.String()
}

func writeRow(out *strings.Builder, name string, r Report) {
	fmt.Fprintf(out, "| %s | %d | %d | %d | %d |\n",
		name, len(r.Results), r.Count(Killed), r.Count(Invalid), r.Count(Survived))
}

// writeList writes the results that have the given outcome, if there are any.
func writeList(out *strings.Builder, title string, r Report, outcome Outcome) {
	if r.Count(outcome) == 0 {
		return
	}
	fmt.Fprintf(out, "\n### %s\n\n", title)
	for _, result := range r.Results {
		if result.Outcome == outcome {
			fmt.Fprintf(out, "- line %d, %s: `%s`\n", result.Line, result.Kind, result.Text)
		}
	}
}
