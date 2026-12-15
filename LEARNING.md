# Learning log

## Words to know

- **Schema**: the rules a document must follow. Gemara writes them in CUE.
- **Definition**: one named set of rules in CUE, such as `#Policy`.
- **Package**: a folder of Go files that belong together.
- **Error value**: Go functions return an error as a normal value. `nil` means nothing went wrong. That is why
  `if err != nil` is everywhere.
- **`%w`**: puts one error inside another, so the message says what we were doing and what went wrong.
- **Fixture**: a sample document used by a test, with a known expected result.

## Milestone 1: the examples command

### How it fits together

```
main.go  ->  schema.Load        reads the rules
         ->  examples.Check     checks each file against them
         ->  prints PASS or FAIL and picks the exit code
```

### go.mod and go.sum

`go.mod` names the project and lists the libraries with exact versions. CUE is fixed at v0.15.4 because Gemara
uses that version, and another version could give other errors. `go.sum` has checksums, so Go can tell if a
download was changed.

### internal/schema/schema.go

| Function | What it does |
|---|---|
| `Load(dir)` | Returns the whole schema as one `cue.Value`. We look up `#Policy` in it |
| `LoadChanged(dir, changed)` | The same, but some files are replaced by text in memory. Only coverage uses it |
| `Files(dir)` | Returns the parsed files, before they are combined. Only coverage uses it |
| `read(dir, changed)` | The shared first half: finds the files and parses them |

Loading has two stages. `load.Instances` finds and parses the files. `BuildInstance` combines them into one
value and finds mistakes such as an unknown name. Both can fail, so both errors are checked.

`read` starts with a small letter, so only this package can use it. Names with a capital letter are public.

### internal/examples/examples.go

| Function | What it does |
|---|---|
| `Check(schema, folder)` | Finds the files, checks each one, returns a list of `Result` |
| `findYAML(folder)` | Walks through the folder and keeps `.yaml` and `.yml` files |
| `checkFile(schema, file)` | Reads the type, finds the definition, validates |

`Check` has two ways to report a problem. Its own error means "I could not do the check", for example because
the folder is missing. `Result.Err` means "this file is wrong". They are separate because they lead to
different exit codes.

`checkFile` does this:
1. It removes a hidden mark (a "byte order mark") that Windows PowerShell can put at the start of a file.
   `DetectType` does not find the type after it.
2. `gemara.DetectType` returns the value of `metadata.type`, for example `Policy`. It has to parse the whole
   file for that, so a repeated key anywhere in the file already fails here.
3. If the type is absent, `DetectType` gives `InvalidArtifact` and no error, so we check for that ourselves.
4. Adding `#` gives the definition name, `#Policy`.
5. `yaml.Validate` compares the document with the definition. The result is `nil` when it matches.

Why not go-gemara's `Load`? It copies YAML into Go structs, ignores fields it does not know, and never reads
the CUE rules.

### cmd/gemara-check/main.go

| Function | What it does |
|---|---|
| `main` | Calls `run` and exits with its number |
| `run` | Looks at the first word and picks the command |
| `runExamples` | Reads the flags, loads the schema, checks, prints |
| `parseArgs` | Reads flags and the folder in either order |
| `indent` | Puts spaces before each error line |
| `fail` | Prints why the command could not run and returns 2. For `--help` it returns 0 |

`run` gets its output as an `io.Writer`, which means "anything you can write text to". The real program gives
it the screen. A test gives it a `strings.Builder` and then reads the text.

### testdata

| Folder | What it is for |
|---|---|
| `good` | Must pass |
| `bad` | The capability has no id, so it must fail |
| `issue-28` | The unfixed templates from pull request #28, filled in. Must fail |
| `issue-28-fixed` | The same documents with the fix. They pass, so the template mistake is the only problem |
| `schema-v1.6.0` | A frozen copy of the rules, so the tests give the same result every time |

### The tests

- `schema_test.go` makes tiny schemas in a temporary folder: one good, one broken, one missing.
- `examples_test.go` checks the folders above, files without a known type, and all 13 document types.
- `main_test.go` runs whole commands and checks the exit code and the output.

### Run it

```powershell
go build ./cmd/gemara-check
.\gemara-check.exe examples .\testdata\good --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expected: two `PASS` lines, then `0`. With `.\testdata\bad` expect one `FAIL` with
`capabilities.0.id: incomplete value string`, then `1`. With `.\testdata\issue-28` expect four `FAIL`, then `1`.

### Questions I should be able to answer

1. Why does the tool use `yaml.Validate` and not go-gemara's `Load`?
2. What is the difference between exit code 1 and exit code 2?
3. Why is there an `issue-28-fixed` folder?

## Milestone 2: the coverage command

### The idea

If I loosen a rule and all tests still pass, no test protects that rule. The tool tries this for the 7 kinds of
rules in the table below, not for every rule. This method is called mutation testing.

### How it fits together

```
Run  ->  readFixtures       reads the test documents and their expected results
     ->  checks that all fixtures are right before any change
     ->  listChanges        numbers every possible change: 0, 1, 2, ...
     ->  try(number)        for each number: apply it, build the schema, run the fixtures
Markdown                    turns the results into a report
```

### internal/coverage/fixtures.go

- `readFixtures` reads `fixtures.yaml` and the documents it lists. The text in backquotes, such as
  `json:"cue-error"`, says which name in the file belongs to which Go field.
- `behaves` answers one question: does this fixture still give its expected result? A valid one must pass. An
  invalid one must fail with the expected message. Failing for another reason does not count.

### internal/coverage/change.go

CUE parses a file into a **syntax tree**: a file contains fields, a field contains a value, and so on. Changing
the tree is safer than changing text, because we know what each part is.

The `walker` visits every part in the same order each time, so number 17 is always the same rule. `hit` writes
down each possible change and answers "is this the one to apply?". With target -1 it never says yes, which is
how `listChanges` only counts.

| Kind | Before | After | Function |
|---|---|---|---|
| optional | `title: string` | `title?: string` | `visitField` |
| drop-hidden | `_check: X` | `_check: (X) \| _` | `visitField` |
| drop-rule | `if ... { }` or `for ... { }` | removed | `visitStruct` |
| allow-empty | `[T, ...T]` | `[...T]` | `visitList` |
| drop-regex | `=~"^[A-Z]"` | `string` | `visitUnary` |
| drop-bound | `>=1` | `number` | `visitUnary` |
| open-enum | `"a" \| "b"` | `string` | `visitBinary` |

In CUE, `_` means "anything". So `(X) | _` accepts anything, but still mentions `X`. CUE does not compile when
a `let` or an import is unused, so this keeps the schema working.

`removeUnusedImports` exists for the same reason. It looks for uses such as `list.Contains` in the tree.
`removeComments` deletes comments first, so the report shows the rule and not the comment above it. `shortText` makes the one-line text for the report.

### internal/coverage/coverage.go

- `Outcome` is a number with a name: `Survived`, `Killed` or `Invalid`. `iota` counts up from 0.
- `Result` contains a `Change` without a field name. This is called embedding. It lets us write `result.Kind`
  instead of `result.Change.Kind`.
- `Run` does the whole job. It first checks that every fixture is right, or all changes would look killed. It
  also stops if it finds no rules to change.
- `try` tests one change. It parses the files again each time, because the last change edited the tree.

The changed files go to CUE as an **overlay**: text in memory that CUE uses instead of the files on disk. This
is why the repo is never edited.

### internal/coverage/report.go

`Markdown` groups the results by schema file. The `files` list keeps the order, because a Go map has no fixed
order. `writeRow` writes a table row and `writeList` writes one list.

### What the result does and does not say

"Survived" does not always mean "missing test". Some changes make no difference, and only a person can tell.
"Invalid" means the schema did not compile, so we learned nothing about the tests.

### Run it

```powershell
.\gemara-check.exe coverage .\testdata\coverage-repo
```

Expected: the total row says 11 changes, 3 killed, 1 invalid, 7 survived. In `coverage_test.go` each of the 11
has its expected result. They were worked out by hand before the first run.

### Questions I should be able to answer

1. Why must all fixtures be right before the first change?
2. Why is an invalid change not counted as killed?
3. Why do 332 surviving changes not mean 332 missing tests?

## Milestone 3: the README

The README says what works, how to run it, and what does not work yet. Each command in it was run first. The
"What does not work yet" list matters as much as the rest, because a reader could otherwise trust a result too
much.

### Questions I should be able to answer

1. Why is `--schema` required?
2. What does `yaml.Validate:39:7` mean in an error?
3. What can `coverage` not decide for me?

## Milestone 4: the research

No new code. I ran `examples` on real files and wrote down the results in `FINDINGS.md`.

- **Two schema versions**: a file can be right for the release and wrong for main. The website's policy example
  is one of those. It is not broken, because it says it is for 1.6.0.
- **Two runs**: if the result changes, something other than the file decides it.
- **A second tool**: `cue vet` agreed in all 30 cases. Both use the same CUE code, so this checks that my tool
  picks the right file, definition and schema. It does not check CUE itself.
- **What was left out**: parts of documents and templates with placeholders. A fail there would mean nothing.

Expected output of the main check: the 7 real files pass on v1.6.0. On main 5 pass, and the policy and the risk
catalog fail with `conflicting values string and {name:...}`. Main wants a role name there, and the file has a
contact with a name and an email.

### Questions I should be able to answer

1. Why does the website's policy example pass on v1.6.0 and fail on main?
2. Why are the `.old-url.yaml` files not counted as broken examples?
3. Why could I not check the templates in the other skills?

## Milestone 5: the bench command

### internal/bench/bench.go

| Function | What it does |
|---|---|
| `Measure(schema, sizes)` | Validates a made-up document 5 times for each size and keeps the times |
| `summarize(size, durations)` | Sorts the times and picks the fastest, middle and slowest |
| `evaluationLog(n)` | Writes a valid EvaluationLog with `n` assessments as text |

- `time.Now()` and `time.Since(start)` work like a stopwatch. Only the validation is between them.
- The times are sorted, so the first is the fastest, the last is the slowest, and number 3 of 5 is the middle.
- A slow run often means the laptop was busy. The middle time is less affected by that than an average.
- On Windows a very short run can even measure as 0 ms, so times of a few milliseconds are not reliable.
- If the document is not valid, `Measure` stops. Timing a failing document would measure something else.
- `%[1]d` in the text means "put the first value here". It is used several times with the same number.

### In main.go

`runBench` loads both schemas first, so a wrong path is reported right away. Then it runs `Measure`
for both and prints one table. `parseSizes` turns `"10,50"` into numbers and refuses anything else. `ms` prints a time in milliseconds.

### Run it

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare .\testdata\schema-v1.6.0 --sizes "10,20"
```

Expected: a table with four rows. Both halves should be close, because it is the same schema twice. The exact
times are different on every run.

### Questions I should be able to answer

1. Why is there one validation before the timing starts?
2. Why show the middle time and not the average?
3. The table shows that main is slower. Why does it not show which rule is slow?
