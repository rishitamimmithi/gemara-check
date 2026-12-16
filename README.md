# gemara-check

A command-line tool for [Gemara](https://github.com/gemaraproj/gemara) schema repositories.

- `examples` checks every YAML file in a folder against a Gemara schema.
- `coverage` finds schema rules that no fixture test protects.
- `bench` times validation on two schema versions.
- `drift` shows which files change from pass to fail between two schema versions.
- `scaling` checks whether validation time grows much faster than the document.

## Build

You need Go 1.26 or newer. In Windows PowerShell:

```powershell
cd C:\Users\rishi\gemara-check
go build ./cmd/gemara-check
```

This creates `gemara-check.exe` in the current folder.

## examples

```powershell
.\gemara-check.exe examples .\testdata\good --schema .\testdata\schema-v1.6.0
```

```
PASS testdata\good\capability-catalog.yaml
PASS testdata\good\policy.yaml
```

A file that does not match is printed as `FAIL`, with the CUE error under it:

```powershell
.\gemara-check.exe examples .\testdata\bad --schema .\testdata\schema-v1.6.0
```

`--schema` is the folder with the Gemara `.cue` files, such as a gemara checkout. It is required because
a file can be valid on one version and not on another. Subfolders are checked too.

In an error, `yaml.Validate:39:7` means line 39, column 7 of the YAML file.

## coverage

```powershell
.\gemara-check.exe coverage C:\path\to\gemara --output report.md
```

It makes one change to the schema at a time, in memory, and runs every fixture listed in
`test/test-data/fixtures.yaml`. Your gemara files are not changed. The report groups the results by schema
file. Without `--output` the report is printed.

It knows these 7 kinds of change:

| Kind | Change |
|---|---|
| optional | A normal field becomes optional |
| drop-rule | An `if` or `for` block inside a definition is removed |
| drop-hidden | A hidden check, such as `_validIds`, accepts anything |
| drop-regex | A text pattern (`=~` or `!~`) becomes `string` |
| drop-bound | `>=` or `<=` becomes `number` |
| open-enum | A choice such as `"a" \| "b"` becomes `string` |
| allow-empty | A list that needs at least one item may be empty |

| Result | Meaning |
|---|---|
| Killed | A fixture noticed the change |
| Survived | No fixture noticed. Either a test is missing, or the change makes no difference |
| Invalid | The changed schema does not compile, so this says nothing about the tests |

A run on gemara main (879a71c, 534 changes) took 3 to 4 minutes on my laptop. For a quick try, use the
sample repo:

```powershell
.\gemara-check.exe coverage .\testdata\coverage-repo
```

## bench

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare C:\path\to\gemara --sizes "10,50,100"
```

It makes up valid EvaluationLogs with the given numbers of assessments, two evidence items in each, and
validates each one 5 times. It prints a Markdown table with the fastest, middle and slowest time.
Times of a few milliseconds are not reliable.

On gemara main (879a71c), 200 assessments took 10 to 25 seconds per validation on my laptop, so start small.

## drift

Catches website how-tos that pass on the pinned version but fail on main.

```powershell
.\gemara-check.exe drift C:\path\to\website\how-to --from .\testdata\schema-v1.6.0 --to C:\path\to\gemara
```

It runs the `examples` check twice, once with each schema, and prints one line per file:

| Line | `--from` | `--to` |
|---|---|---|
| `SAME-PASS` | pass | pass |
| `SAME-FAIL` | fail | fail |
| `REGRESSED` | pass | fail |
| `FIXED` | fail | pass |

Under a `REGRESSED` line is the first error from the `--to` schema. To see all four answers, use the small
made-up schemas in `testdata\drift`:

```powershell
.\gemara-check.exe drift .\testdata\drift\examples --from .\testdata\drift\from --to .\testdata\drift\to
```

What it does not prove:

- `SAME-FAIL` does not mean the same error. The file can fail for a new reason on `--to`.
- `REGRESSED` does not say that the file or the schema is wrong. A new version may reject it on purpose.
- `SAME-PASS` does not mean the document still means the same thing on `--to`.
- Only the files in the folder are checked. It says nothing about other documents people have.
- It has the same limits as `examples`: no YAML inside Markdown, and no way to skip files.

## scaling

```powershell
.\gemara-check.exe scaling .\testdata\schema-v1.6.0 --small 250 --large 500 --threshold 3
```

For each document shape, it makes a small and a large document, times their validation and prints the ratio of
the two times. These are also the default sizes and threshold.

| Shape | What the size counts |
|---|---|
| EvaluationLog with evidence | assessments, two evidence items each (the shape `bench` uses) |
| AuditLog with evidence | audit results, two evidence items each |
| EvaluationLog with one long evidence list | evidence items, all in one assessment |

Each time is the middle of 3 runs. If the first run takes more than 20 seconds, that one run is used and the
table says `(1 run)`. Twice the size gives a ratio near 2 when the time grows with the document.

On gemara main (879a71c) these sizes can take many minutes. Start with `--small 50 --large 100`.

What it does not prove:

- A ratio under the threshold does not mean validation is fast. It only compares two sizes.
- A high ratio does not say which rule is slow.
- Only these three shapes are tried. Another document could be much slower.
- Timings come from one machine and change from run to run. A ratio near the threshold can go either way.
- At small sizes a ratio means little, because a few milliseconds cannot be timed well.
- Only validation is timed. In a whole command run, program startup dominates at small sizes.

## Exit codes

Read the exit code in PowerShell with `$LASTEXITCODE`.

| Code | Meaning |
|---|---|
| 0 | `examples`: every file passed. `coverage`: the run finished, even if changes survived. `bench`: the run finished. `drift`: no file regressed. `scaling`: no ratio above the threshold |
| 1 | `examples`: at least one file failed. `drift`: at least one file regressed. `scaling`: a ratio above the threshold |
| 2 | The command could not run, for example because a folder is missing |

## Tests

```powershell
go test ./...
```

## What does not work yet

- `examples` may not show every error in a file. Fix what it shows and run it again.
- `examples` reports every YAML file that is not a Gemara document as `FAIL`. There is no way to skip files.
- `examples` does not read YAML inside Markdown files.
- If a file has several YAML documents, `examples` uses the type of the first one for all of them.
- If `--schema` points to a CUE folder that is not a Gemara schema, every file is reported as `FAIL`.
- `coverage` does not try other kinds of rules, such as `>`, `<`, `!=`, fields marked `!`, or a plain type such
  as `string`. The report does not list them.
- `coverage` cannot tell a missing test from a change that makes no difference. A person has to decide.
- `coverage` does not use the `cue-excludes` lines in `fixtures.yaml`. A change that only those lines would
  notice is counted as survived.
- `coverage` needs `fixtures.yaml`, which gemara v1.6.0 does not have.
- `bench` tests only one document shape, and only EvaluationLogs that are valid on both versions.
- There is no GitHub Action yet.

## License

My code is under the MIT license, see `LICENSE`. `testdata/schema-v1.6.0` is copied unchanged from
gemaraproj/gemara v1.6.0 and stays under Apache-2.0, see `testdata/schema-v1.6.0/LICENSE`.
