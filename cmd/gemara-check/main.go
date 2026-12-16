// Command gemara-check runs checks for Gemara schema repositories.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/errors"

	"github.com/rishitamimmithi/gemara-check/internal/bench"
	"github.com/rishitamimmithi/gemara-check/internal/coverage"
	"github.com/rishitamimmithi/gemara-check/internal/drift"
	"github.com/rishitamimmithi/gemara-check/internal/examples"
	"github.com/rishitamimmithi/gemara-check/internal/scaling"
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
  gemara-check bench <schema-path> --compare <schema-path> [--sizes 10,50,100]
  gemara-check drift <examples-folder> --from <schema-path> --to <schema-path>
  gemara-check scaling <schema-path> [--small 250] [--large 500] [--threshold 3]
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
	case "bench":
		return runBench(args[1:], stdout, stderr)
	case "drift":
		return runDrift(args[1:], stdout, stderr)
	case "scaling":
		return runScaling(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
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
		// Print the report instead, so a long run is not lost.
		fmt.Fprint(stdout, report.Markdown())
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%d changes: %d killed, %d invalid, %d survived\nreport written to %s\n",
		len(report.Results), report.Count(coverage.Killed), report.Count(coverage.Invalid),
		report.Count(coverage.Survived), *output)
	return exitOK
}

// runBench times validation on two schema versions and prints a Markdown table.
func runBench(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("bench", flag.ContinueOnError)
	flags.SetOutput(stderr)
	compare := flags.String("compare", "", "folder with the second schema version (required)")
	sizeList := flags.String("sizes", "10,50,100", "numbers of assessments to test, separated by commas")
	first, err := parseArgs(flags, args)
	if err != nil {
		return fail(stderr, err)
	}
	if *compare == "" {
		return fail(stderr, fmt.Errorf("--compare is required"))
	}
	sizes, err := parseSizes(*sizeList)
	if err != nil {
		return fail(stderr, err)
	}

	// Load both before timing, so a wrong path is reported right away.
	paths := []string{first, *compare}
	var schemas []cue.Value
	for _, path := range paths {
		value, err := schema.Load(path)
		if err != nil {
			return fail(stderr, err)
		}
		schemas = append(schemas, value)
	}

	fmt.Fprintf(stdout, "| Schema | Assessments | Fastest | Middle | Slowest |\n|---|---|---|---|---|\n")
	for i, path := range paths {
		timings, err := bench.Measure(schemas[i], sizes)
		if err != nil {
			return fail(stderr, fmt.Errorf("%s: %w", path, err))
		}
		for _, t := range timings {
			fmt.Fprintf(stdout, "| %s | %d | %s | %s | %s |\n", path, t.Size, ms(t.Min), ms(t.Median), ms(t.Max))
		}
	}
	return exitOK
}

// runDrift exits 1 only when a file that passed on --from fails on --to.
func runDrift(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("drift", flag.ContinueOnError)
	flags.SetOutput(stderr)
	fromPath := flags.String("from", "", "folder with the older schema (required)")
	toPath := flags.String("to", "", "folder with the newer schema (required)")
	folder, err := parseArgs(flags, args)
	if err != nil {
		return fail(stderr, err)
	}
	if *fromPath == "" || *toPath == "" {
		return fail(stderr, fmt.Errorf("--from and --to are required"))
	}

	from, err := schema.Load(*fromPath)
	if err != nil {
		return fail(stderr, err)
	}
	to, err := schema.Load(*toPath)
	if err != nil {
		return fail(stderr, err)
	}
	results, err := drift.Compare(from, to, folder)
	if err != nil {
		return fail(stderr, err)
	}

	code := exitOK
	for _, result := range results {
		fmt.Fprintf(stdout, "%s %s\n", result.Status, result.File)
		if result.Status == drift.Regressed {
			code = exitFail
			fmt.Fprint(stdout, indent(errors.Details(firstError(result.Err), nil)))
		}
	}
	return code
}

// firstError returns the first of the errors, in the order examples prints them.
func firstError(err error) error {
	return errors.Errors(errors.Sanitize(errors.Promote(err, "")))[0]
}

const scalingCaveat = "Caveat: timings come from one machine. Only validation is timed; " +
	"in a whole command run, CLI startup dominates at small sizes."

// runScaling exits 1 when the time grows by more than --threshold from the small
// document to the large one.
func runScaling(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("scaling", flag.ContinueOnError)
	flags.SetOutput(stderr)
	small := flags.Int("small", 250, "size of the small document")
	large := flags.Int("large", 500, "size of the large document")
	threshold := flags.Float64("threshold", 3, "highest ratio of large time to small time")
	path, err := parseArgs(flags, args)
	if err != nil {
		return fail(stderr, err)
	}
	if *small < 1 || *large <= *small {
		return fail(stderr, fmt.Errorf("--small must be above 0 and --large must be above --small"))
	}
	// Written this way so that NaN is refused too.
	if !(*threshold > 0) {
		return fail(stderr, fmt.Errorf("--threshold must be above 0"))
	}

	value, err := schema.Load(path)
	if err != nil {
		return fail(stderr, err)
	}

	fmt.Fprintln(stdout, scalingCaveat)
	fmt.Fprintf(stdout, "\n| Shape | %d | %d | Ratio |\n|---|---|---|---|\n", *small, *large)
	code := exitOK
	for _, shape := range bench.Shapes {
		// Each row is printed when it is ready, because a large size can take minutes.
		result, err := scaling.Measure(value, shape, *small, *large)
		if err != nil {
			return fail(stderr, err)
		}
		verdict := ""
		if result.Ratio() > *threshold {
			verdict = " above threshold"
			code = exitFail
		}
		fmt.Fprintf(stdout, "| %s | %s | %s | %.2f%s |\n",
			shape.Name, timing(result.Small), timing(result.Large), result.Ratio(), verdict)
	}
	return code
}

// timing prints a time, and says so when it comes from fewer runs than usual.
func timing(t scaling.Timing) string {
	if t.Runs < scaling.Runs {
		return ms(t.Time) + " (1 run)"
	}
	return ms(t.Time)
}

// parseSizes turns "10,50" into the numbers 10 and 50.
func parseSizes(list string) ([]int, error) {
	var sizes []int
	for _, text := range strings.Split(list, ",") {
		size, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || size < 1 {
			return nil, fmt.Errorf("--sizes: %q is not a whole number above 0", text)
		}
		sizes = append(sizes, size)
	}
	return sizes, nil
}

// ms prints a duration in milliseconds with one decimal.
func ms(d time.Duration) string {
	return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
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

// fail prints why the command could not run. Asking for help is not a failure,
// and the flag package has already printed the help text.
func fail(stderr io.Writer, err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	fmt.Fprintf(stderr, "error: %v\n", err)
	return exitError
}
