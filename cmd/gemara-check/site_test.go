package main

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	sitePre      = regexp.MustCompile(`(?s)<pre( class="cmd")?><code>(.*?)</code></pre>`)
	siteTag      = regexp.MustCompile(`(?s)<[^>]*>`)
	numberWord   = regexp.MustCompile(`[0-9A-Za-z.]*[0-9][0-9A-Za-z.]*`)
	commandFence = regexp.MustCompile("(?s)```powershell\n(.*?)\n```")
)

// readText reads a file with Unix line endings, so a Windows checkout gives the
// same result.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// numbers returns every word with a digit in it, such as 534, 12.11 or v1.6.0.
func numbers(text string) []string {
	var found []string
	for _, word := range numberWord.FindAllString(text, -1) {
		found = append(found, strings.Trim(word, "."))
	}
	return found
}

// checkPage returns what is on a page but not in the notes. A command block must
// be the same as a whole PowerShell block in the notes. Any other block must
// appear somewhere in them, and so must every number. It cannot tell whether a
// number is used for the right thing.
func checkPage(page, notes string) []string {
	commands := map[string]bool{}
	for _, match := range commandFence.FindAllStringSubmatch(notes, -1) {
		commands[match[1]] = true
	}
	known := map[string]bool{}
	for _, number := range numbers(notes) {
		known[number] = true
	}

	var problems []string
	for _, match := range sitePre.FindAllStringSubmatch(page, -1) {
		block := html.UnescapeString(match[2])
		if match[1] != "" && !commands[block] {
			problems = append(problems, "command block: "+block)
		}
		if match[1] == "" && !strings.Contains(notes, block) {
			problems = append(problems, "output block: "+block)
		}
	}
	for _, number := range numbers(html.UnescapeString(siteTag.ReplaceAllString(page, " "))) {
		if !known[number] {
			problems = append(problems, "number: "+number)
		}
	}
	return problems
}

func TestSiteMatchesNotes(t *testing.T) {
	notes := readText(t, "../../FINDINGS.md") + "\n" + readText(t, "../../STATUS.md")
	pages, err := filepath.Glob("../../site/*.html")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no site pages found (%v)", err)
	}
	blocks := 0
	for _, path := range pages {
		page := readText(t, path)
		found := len(sitePre.FindAllString(page, -1))
		// A block written another way would be skipped without this.
		if all := strings.Count(page, "<pre"); found != all {
			t.Errorf("%s: %d of %d <pre> blocks could be read", path, found, all)
		}
		blocks += found
		for _, problem := range checkPage(page, notes) {
			t.Errorf("%s: not in FINDINGS.md or STATUS.md: %s", path, problem)
		}
	}
	if blocks == 0 {
		t.Error("the site has no command or output blocks")
	}
}

func TestCheckPageFindsProblems(t *testing.T) {
	notes := "Expect 534 changes.\n\n```powershell\ngo test ./...\ngo build\n```\n"
	tests := []struct {
		name, page string
		problems   int
	}{
		{"same command", `<pre class="cmd"><code>go test ./...` + "\n" + `go build</code></pre>`, 0},
		{"part of a command", `<pre class="cmd"><code>go test ./...</code></pre>`, 1},
		{"unknown command", `<pre class="cmd"><code>go run</code></pre>`, 1},
		{"unknown output", `<pre><code>all good</code></pre>`, 1},
		{"known number", `<p>534 changes</p>`, 0},
		{"unknown number", `<p>535 changes</p>`, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := checkPage(test.page, notes); len(got) != test.problems {
				t.Errorf("got %d problems, want %d: %q", len(got), test.problems, got)
			}
		})
	}
}
