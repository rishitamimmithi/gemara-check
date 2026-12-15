// Command gemara-check runs checks for Gemara schema repositories.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cuelang.org/go/cue/errors"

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
