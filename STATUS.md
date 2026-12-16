# Status

Last updated 2026-12-16. The Risk Catalog result is filed as gemaraproj/website issue #101.

- My code is under the MIT license. `testdata/schema-v1.6.0` is copied unchanged from gemaraproj/gemara v1.6.0 and
  stays under Apache-2.0.
- The site is published at https://rishitamimmithi.github.io/gemara-check/ by the pages workflow.
- The work up to commit b8d7e71 is pushed, and both workflows passed on GitHub at that commit.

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
| 9. GitHub Action | Works on GitHub. `action.yml` runs `examples`, `drift` or `scaling` and passes the exit code on. `test.yml` runs `go vet` and `go test` on Linux and Windows. `action-selftest.yml` runs the Action on `testdata`. `docs/example-website-drift.yml` is an example for the website and does not run here |

Main results:

- The website's policy and risk catalog examples pass on v1.6.0, the version they name, and fail on main.
- On main, an EvaluationLog with 200 assessments took about 10 to 25 seconds across runs (9.6 s middle time in the
  author's run) to validate. On v1.6.0 it took less than half a second.
- On main, the evidence-ID reuse check makes a large AuditLog slow, the same as gemara issue #761. A guard that
  skips IDs used only once fixed it in my runs: 12.11 s became 0.23 s with 200 results.

## Reproduced by the author

- `coverage` on gemara main (879a71c): 534 changes, 172 killed, 30 invalid, 332 survived. The 332 is an upper bound,
  because `cue-excludes` is ignored. The breakdown by kind of change in `FINDINGS.md` is reproduced too.
- `coverage` on the small sample repo: 11 changes, 3 killed, 1 invalid, 7 survived.
- `examples` on `good`: 2 `PASS`, exit code 0. On `bad`: 1 `FAIL`, exit code 1.
- A quick `bench` run of v1.6.0 against itself: 4 rows.
- `examples` on `issue-28`: 4 `FAIL`, exit code 1. On `issue-28-fixed`: 3 `PASS`, exit code 0.
- `drift` on `issue-28-fixed` from v1.6.0 to main: all 3 files `REGRESSED`.
- The gemara examples pass on v1.6.0 and on main.
- The gemara-ai skills have no YAML files to check.
- The website's policy and risk catalog examples pass on v1.6.0 and fail on main, checked by hand with `cue vet`.
  Filed as website issue #101 for the Risk Catalog guide. Website issue #94 already notes the Policy half.
- All the website results in section 3 of `FINDINGS.md`: the YAML files, the tutorials folder, the YAML copied out
  of the pages, and `drift`. The second check with `cue` is only spot-checked: 4 of 30 cases, pass or fail agreed
  in all 4.
- `drift` on `testdata\drift`: `FIXED`, `REGRESSED`, `SAME-FAIL` and `SAME-PASS`, exit code 1.
- `scaling` on v1.6.0: all ratios under 3, exit code 0.
- `scaling` on main and v1.6.0 with sizes 50 and 100: all ratios above 3 on main and under 3 on v1.6.0.
- The AuditLog cause and fix, with the times in section 7 of `FINDINGS.md`. The script is `scripts/audit_scaling.py`,
  and the command is in the same section.
- `scaling` with the AuditLog guard, sizes 50 and 100, a single run: the AuditLog ratio went from 6.23 on main to
  1.91 with the guard. The EvaluationLog stayed slow in both copies.
- The EvaluationLog times in section 6 of `FINDINGS.md`, a single run: main was slower at every size, and from 100
  to 200 assessments main grew 7.2 times and v1.6.0 2.1 times.
- `go test` passes in all 7 packages.
- Both workflows passed on GitHub at commit b8d7e71, on `ubuntu-latest` and `windows-latest`: `test` and the
  Action self-test. "Check the exit codes" printed `ok` for all four: `drift` outcome is failure, `drift` exit
  code is 1, `examples` exit code is 0, `scaling` exit code is 0.
- Triage of 20 surviving changes from the coverage run on main: 5 of the 20 are checked with the blocks in
  "Check it yourself" in `TRIAGE.md`. 4 are missing tests (cases 2, 16, 17 and 18: FAIL unchanged, PASS
  changed). 1 makes no difference (case 12: FAIL on both, because the rule is repeated at mappingdocument.cue
  lines 49 and 83). The other 15 are not yet checked.

Everything else is not yet reproduced by the author. That includes the run of my old coverage program, which is
optional.

## Not done, and why

- **The templates in the other gemara-ai skills were not checked.** They have placeholders, so someone has to
  choose values first.
- **Most of the 332 surviving changes are not triaged.** `TRIAGE.md` looks at a sample of 20, and only 5 of
  those are checked by the author. The other 15 are guesses.
- **The Action does not do everything.** It runs only `examples`, `drift` and `scaling`, does not fetch a schema,
  does not comment on pull requests, has no release tag, and is not tried on macOS. `scaling` on shared CI
  machines can pass one run and fail the next when a ratio is near the threshold.
- **The website example is not tried in the website repo.** It is in `docs/` only.

## Use it on your own files

`go install` works with the module path as it is. I tried it on 2026-12-16 and it built commit 7c4aaf8:

```powershell
go install github.com/rishitamimmithi/gemara-check/cmd/gemara-check@latest
```

The tool does not download a schema, so clone gemara at the versions you want to compare:

```powershell
git clone --branch v1.6.0 https://github.com/gemaraproj/gemara.git gemara-v1.6.0
git clone https://github.com/gemaraproj/gemara.git gemara-main
```

Then point it at a folder of your own YAML documents:

```powershell
gemara-check examples .\my-documents --schema .\gemara-v1.6.0
```

```powershell
gemara-check drift .\my-documents --from .\gemara-v1.6.0 --to .\gemara-main
```

```powershell
gemara-check scaling .\gemara-main
```

I ran all three with a copy of `testdata\issue-28` as `my-documents`: `examples` gave 4 `FAIL` and exit code 1,
`drift` gave 4 `SAME-FAIL` and exit code 0. `scaling` on v1.6.0 gave 3 ratios under 3 and exit code 0. On
gemara main (879a71c) it gave ratios of 8.25, 9.11 and 7.35, all above the threshold, and exit code 1. That run
took about 8 minutes. Single run. Not yet reproduced by the author.

In CI, this is the workflow from `docs/example-website-drift.yml`, without its opening comments. It is written
for the website repo, so `website/how-to` is the folder it checks:

```yaml
name: schema drift

on:
  pull_request:

permissions:
  contents: read

env:
  # The Gemara version the how-to guides name. Change it when the guides move.
  GEMARA_PINNED: v1.6.0

jobs:
  drift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          path: website

      - uses: actions/checkout@v4
        with:
          repository: gemaraproj/gemara
          ref: ${{ env.GEMARA_PINNED }}
          path: gemara-pinned

      - uses: actions/checkout@v4
        with:
          repository: gemaraproj/gemara
          ref: main
          path: gemara-main

      # Use a full commit SHA in place of @main, so a change to gemara-check
      # cannot change this check without a pull request here.
      - uses: rishitamimmithi/gemara-check@main
        with:
          command: drift
          path: website/how-to
          from: gemara-pinned
          to: gemara-main
```

A `REGRESSED` file, one that passes on the pinned version and fails on main, fails the job. A file that fails
on both is `SAME-FAIL` and does not.

## Check my work

In Windows PowerShell:

```powershell
cd C:\Users\rishi\gemara-check
git log --oneline
go vet ./...
go test ./...
go build ./cmd/gemara-check
```

Expect `ok` for all 7 packages.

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

## What I was unsure about

1. **`risks.yaml` from #28 fails with a YAML error, not a CUE error.** `DetectType` stops at the repeated key
   first. A separate test shows that `#Policy` rejects the file too.
2. **`examples` can hide errors.** `yaml.Validate` can stop before listing all of them. `cue vet` showed more for
   `issue-28\adherence.yaml`. For the website's `risk-catalog-example.yaml` on main, `cue` reported 2 errors
   (`owner.accountable.0` and `owner.responsible.0`) and `examples` only the `owner.responsible.0` one.
3. **I chose the values in the filled-in #28 documents.** The fixed versions pass, so the values are valid, but
   someone else could fill them in differently.
4. **The 7 `.old-url.yaml` files on the website show as `FAIL`.** They are not Gemara documents. I kept them in
   the results and explained them, because the tool has no way to skip files.
5. **`coverage` ignores `cue-excludes`,** so some of the 332 could be noticed by gemara's own test.
6. **The timings are from one laptop, with a few made-up document shapes and other programs running.** Only the
   AuditLog slowdown was traced to a rule.
7. **`go.mod` says `go 1.26.0`,** the lowest version go-gemara allows. I only tested with 1.27.5.
