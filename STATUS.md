# Status

Last updated 2026-12-16. No issue or comment was posted on GitHub as part of this work.

- **The repo has no license yet.** It is public on GitHub, so this is the next thing to choose.
- **The site is not published.** It only opens from the `site/` folder.
- The work up to commit 2dbbda8 is pushed. The commits after it are not.

## Done

| Milestone | Result |
|---|---|
| 1. `examples` command | Works and is tested. The #28 failures reproduce on v1.6.0 |
| 2. `coverage` command | Works and is tested. Gives 534 changes, 172 killed, 30 invalid, 332 survived on gemara main, the same as my old program |
| 3. README | Written. It also lists what does not work |
| 4. Research | Done for all whole documents. Results are in `FINDINGS.md` |
| 5. `bench` command | Works and is tested. Timings are in `FINDINGS.md` |
| 6. `drift` command | Works and is tested. Shows which files change from pass to fail between two schema versions. It does not show that either version is right |
| 7. `scaling` command | Works and is tested. Shows how much longer a document of twice the size takes. It does not show which rule is slow |
| 8. Site | Done. Plain HTML and CSS in `site/`, open `site\index.html`. A test fails if a command block, an output block or a number on the site is missing from the notes |

Main results:

- The website's policy and risk catalog examples pass on v1.6.0, the version they name, and fail on main.
- On main, an EvaluationLog with 200 assessments took 10 to 25 seconds to validate. On v1.6.0 it took less than
  half a second.
- On main, the evidence-ID reuse check makes a large AuditLog slow, the same as gemara issue #761. A guard that
  skips IDs used only once fixed it in my runs: 12.11 s became 0.23 s with 200 results.

## Reproduced by the author

- `coverage` on gemara main (879a71c): 534 changes, 172 killed, 30 invalid, 332 survived. The 332 is an upper bound,
  because `cue-excludes` is ignored.
- `coverage` on the small sample repo: 11 changes, 3 killed, 1 invalid, 7 survived.
- `examples` on `issue-28`: 4 `FAIL`, exit code 1. On `issue-28-fixed`: 3 `PASS`, exit code 0.
- `drift` on `testdata\drift`: `FIXED`, `REGRESSED`, `SAME-FAIL` and `SAME-PASS`, exit code 1.
- `scaling` on v1.6.0: all ratios under 3, exit code 0.
- The AuditLog cause and fix, with the times in section 7 of `FINDINGS.md`.
- `go test` passes in all 7 packages. It can fail now and then, see "Known problem".

Everything else is not yet reproduced by the author.

## Not done, and why

- **The templates in the other gemara-ai skills were not checked.** They have placeholders, so someone has to
  choose values first.
- **The 332 surviving changes are not triaged.** It was not part of this work.
- **The GitHub Action is not started.** It is a later milestone.
- **The repo link on the site is a TODO.** It goes in the Source section of `site\about.html`.
- **The exact command for my AuditLog guard times is not written down.** `FINDINGS.md` has a command for a similar
  run, which I have not reproduced yet.

## Check my work

In Windows PowerShell:

```powershell
cd C:\Users\rishi\gemara-check
git log --oneline
go vet ./...
go test ./...
go build ./cmd/gemara-check
```

Expect `ok` for all 7 packages. Sometimes `cmd/gemara-check` fails with `too quick to time`. Then run it again, see
below.

```powershell
.\gemara-check.exe examples .\testdata\good --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect 2 `PASS` and `0`.

```powershell
.\gemara-check.exe examples .\testdata\bad --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect 1 `FAIL` with `capabilities.0.id: incomplete value string` and `1`.

```powershell
.\gemara-check.exe examples .\testdata\issue-28 --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
.\gemara-check.exe examples .\testdata\issue-28-fixed --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect 4 `FAIL` and `1`, then 3 `PASS` and `0`.

```powershell
.\gemara-check.exe coverage .\testdata\coverage-repo
```

Expect `| Total | 11 | 3 | 1 | 7 |` in the table.

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare .\testdata\schema-v1.6.0 --sizes "10,20"
```

Expect 4 rows. The times are different on every run.

```powershell
.\gemara-check.exe drift .\testdata\drift\examples --from .\testdata\drift\from --to .\testdata\drift\to
$LASTEXITCODE
```

Expect one each of `FIXED`, `REGRESSED`, `SAME-FAIL` and `SAME-PASS`, then `1`.

```powershell
.\gemara-check.exe scaling .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect 3 rows with ratios under 3, then `0`. The times are different on every run, and a busy computer can
change the ratios.

The full coverage run takes 3 to 4 minutes. It uses a copy, so the gemara folder is not touched:

```powershell
$T = "$env:TEMP\gemara-research"
New-Item -ItemType Directory -Force $T | Out-Null
git -C C:\Users\rishi\gemara archive -o "$T\gemara-main.zip" 879a71c
Expand-Archive -Force "$T\gemara-main.zip" "$T\gemara-main"
.\gemara-check.exe coverage "$T\gemara-main" --output report.md
```

Expect `534 changes: 172 killed, 30 invalid, 332 survived`.

The commands for the website and the timings are in `FINDINGS.md`.

## Known problem

**The `scaling` tests in `cmd/gemara-check` sometimes fail.** They time a document of size 5, and Windows can measure
that as 0 ms, so the command stops with `too quick to time`. In 10 runs of that package in a row, 3 failed. The tool
is right to stop, but the tests need a larger `--small`. This is not fixed yet.

## What I was unsure about

1. **`risks.yaml` from #28 fails with a YAML error, not a CUE error.** `DetectType` stops at the repeated key
   first. A separate test shows that `#Policy` rejects the file too.
2. **`examples` can hide errors.** `yaml.Validate` can stop before listing all of them. `cue vet` showed more for
   `issue-28\adherence.yaml`.
3. **I chose the values in the filled-in #28 documents.** The fixed versions pass, so the values are valid, but
   someone else could fill them in differently.
4. **The 7 `.old-url.yaml` files on the website show as `FAIL`.** They are not Gemara documents. I kept them in
   the results and explained them, because the tool has no way to skip files.
5. **`coverage` ignores `cue-excludes`,** so some of the 332 could be noticed by gemara's own test.
6. **The timings are from one laptop, with a few made-up document shapes and other programs running.** Only the
   AuditLog slowdown was traced to a rule.
7. **`go.mod` says `go 1.26.0`,** the lowest version go-gemara allows. I only tested with 1.27.5.
8. **The repo has no license yet.** I still have to choose one.
