// Command gemara-check runs checks for Gemara schema repositories.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cuelang.org/go/cue/errors"

	"github.com/rishitamimmithi/gemara-check/internal/coverage"
	"github.com/rishitamimmithi/gemara-check/internal/examples"
	"github.com/rishitamimmithi/gemara-check/internal/schema"
)

// Exit codes. exitError means the check could not run at all.
const (
	exitOK    = 0
	exitFail  = 1
	exitError = 2
)

const usage = `Usage:
  gemara-check examples <folder> --schema <path>
  gemara-check coverage <repo-path> [--output report.md]
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run picks the command and returns the exit code. It is separate from main so
// tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitError
	}
	switch args[0] {
	case "examples":
		return runExamples(args[1:], stdout, stderr)
	case "coverage":
		return runCoverage(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n%s", args[0], usage)
		return exitError
	}
}

func runExamples(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("examples", flag.ContinueOnError)
	flags.SetOutput(stderr)
	schemaPath := flags.String("schema", "", "folder with the Gemara .cue files (required)")
	folder, err := parseArgs(flags, args)
	if err != nil {
		return fail(stderr, err)
	}
	if *schemaPath == "" {
		return fail(stderr, fmt.Errorf("--schema is required"))
	}

	value, err := schema.Load(*schemaPath)
	if err != nil {
		return fail(stderr, err)
	}
	results, err := examples.Check(value, folder)
	if err != nil {
		return fail(stderr, err)
	}

	code := exitOK
	for _, result := range results {
		if result.Err == nil {
			fmt.Fprintf(stdout, "PASS %s\n", result.File)
			continue
		}
		code = exitFail
		fmt.Fprintf(stdout, "FAIL %s\n%s", result.File, indent(errors.Details(result.Err, nil)))
	}
	return code
}

// runCoverage exits 0 even when changes survive, because a survivor can be a
// change that makes no difference. The report is for a person to read.
func runCoverage(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coverage", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "", "file to write the Markdown report to (default: print it)")
	repo, err := parseArgs(flags, args)
	if err != nil {
		return fail(stderr, err)
	}

	report, err := coverage.Run(repo, stderr)
	if err != nil {
		return fail(stderr, err)
	}
	if *output == "" {
		fmt.Fprint(stdout, report.Markdown())
		return exitOK
	}
	if err := os.WriteFile(*output, []byte(report.Markdown()), 0o644); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%d changes: %d killed, %d invalid, %d survived\nreport written to %s\n",
		len(report.Results), report.Count(coverage.Killed), report.Count(coverage.Invalid),
		report.Count(coverage.Survived), *output)
	return exitOK
}

// parseArgs reads the flags and the one folder argument, in either order.
// The flag package stops at the first argument that is not a flag, so the
// arguments after the folder are parsed in a second round.
func parseArgs(flags *flag.FlagSet, args []string) (string, error) {
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if flags.NArg() == 0 {
		return "", fmt.Errorf("missing folder argument")
	}
	folder := flags.Arg(0)
	if err := flags.Parse(flags.Args()[1:]); err != nil {
		return "", err
	}
	if flags.NArg() > 0 {
		return "", fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return folder, nil
}

// indent puts four spaces before each line, so errors stand out under their file.
func indent(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return "    " + strings.Join(lines, "\n    ") + "\n"
}

// fail prints why the command could not run.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "error: %v\n", err)
	return exitError
}
