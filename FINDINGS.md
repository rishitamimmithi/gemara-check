# Findings

Every command below is for Windows PowerShell, run from `C:\Users\rishi\gemara-check` after
`go build ./cmd/gemara-check`. All runs were done on 2026-12-16 on my laptop, one after the other.

The last two columns mean different things:

- "Same in a second run": the command was run twice on this laptop, and whether the output was the same.
- "Reproduced by the author": I ran the command again myself and got the result. "Spot-checked by the author": I
  ran some of the cases again, not all. Everything else is not yet reproduced by the author. Nobody else has
  checked any of it.

| # | Question | Result | Same in a second run | Reproduced by the author |
|---|---|---|---|---|
| 1 | Does `coverage` match my known numbers on gemara main? | Yes, exactly | Yes | Yes, the totals and the breakdown |
| 2 | Do the gemara examples validate? | Yes, on v1.6.0 and on main | Yes | Yes |
| 3 | Do the website examples validate? | Yes on v1.6.0. Policy and risk catalog fail on main | Yes | Yes. The second check with `cue` is spot-checked, 4 of 30 cases |
| 4 | Do the gemara-ai skills validate? | Not answered, they have no whole documents | Yes (no files found) | Yes |
| 5 | Do the templates from pull request #28 fail? | Yes on v1.6.0, and the fixed ones pass | Yes | Yes, on v1.6.0 and on main |
| 6 | How long does an EvaluationLog take to validate? | Main was slower than v1.6.0 at every size | Same pattern in 3 runs, times differ | Yes, in one run |
| 7 | Does the time grow faster than the document? | On main, yes. For an AuditLog the cause is the evidence-ID reuse check | Main: over 3 in every run, ratios differ. v1.6.0: 1 run | Yes for the AuditLog cause and fix, for the earlier runs, and for the runs with the guard in one run |

Checks of the tool on its own sample files. The commands are in `STATUS.md`:

| Check | Result | Reproduced by the author |
|---|---|---|
| `coverage` on `testdata\coverage-repo` | 11 changes: 3 killed, 1 invalid, 7 survived | Yes |
| `drift` on `testdata\drift` | One each of `FIXED`, `REGRESSED`, `SAME-FAIL` and `SAME-PASS`, exit code 1 | Yes |
| `scaling` on v1.6.0 with the default sizes, 250 and 500 | All 3 ratios under 3, exit code 0 | Yes |
| `go test ./...` | `ok` for all 7 packages | Yes |
| `examples` on `testdata\good` and `testdata\bad` | 2 `PASS` and exit code 0, then 1 `FAIL` and exit code 1 | Yes |
| `bench` on v1.6.0 against itself | 4 rows | Yes |

## Setup

Copies the repos into a temporary folder, so nothing is run inside the originals:

```powershell
$T = "$env:TEMP\gemara-research"
New-Item -ItemType Directory -Force $T | Out-Null
git clone https://github.com/gemaraproj/website.git "$T\website"
git -C "$T\website" checkout e6c81957759c3b7b4d1a8244bfa13096bd37616a
git -C C:\Users\rishi\gemara archive -o "$T\gemara-main.zip" 879a71c
Expand-Archive -Force "$T\gemara-main.zip" "$T\gemara-main"
git -C C:\Users\rishi\gemara-ai archive -o "$T\gemara-ai.zip" cb571a9
Expand-Archive -Force "$T\gemara-ai.zip" "$T\gemara-ai"
```

| Name below | Version |
|---|---|
| v1.6.0 | gemara tag v1.6.0, commit 14a8b1c, the copy in `testdata\schema-v1.6.0` |
| main | gemara commit 879a71c. On 2026-12-16 this was the latest commit on main |
| website | commit e6c8195 |
| gemara-ai | commit cb571a9 (main, before my fix in #28) |

In raw errors, I shortened the temporary folder to `$T`.

## 1. Coverage on gemara main

```powershell
.\gemara-check.exe coverage "$T\gemara-main" --output report.md
```

```
534 changes: 172 killed, 30 invalid, 332 survived
```

Reproduced by the author: the totals and the breakdown by kind of change below. Not yet reproduced by the author:
the run of my old program. That check is optional.

This matches my known result. Two runs of the final version gave identical reports. My old program, run again on the same files,
gave the same totals, the same 332 surviving changes and the same 30 invalid changes.

The old program and the new command share the same logic, so this shows the move was correct. It does not
check the method itself.

| Kind of change | Survived | Invalid |
|---|---|---|
| optional | 206 | 0 |
| allow-empty | 88 | 0 |
| drop-rule | 18 | 30 |
| drop-hidden | 10 | 0 |
| open-enum | 9 | 0 |
| drop-regex | 1 | 0 |

The 332 is an upper bound, because `coverage` ignores the `cue-excludes` lines in `fixtures.yaml`. A sample of 20 of the surviving
changes is triaged in TRIAGE.md; 5 of those are checked by the author (4 missing tests, 1 makes no difference). I do not know how many are missing tests.

## 2. gemara examples

```powershell
.\gemara-check.exe examples "$T\gemara-main\examples" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\gemara-main\examples" --schema "$T\gemara-main"
```

Both files pass on both versions.

Reproduced by the author.

## 3. Website guides and tutorials

Reproduced by the author, except the second check with `cue` at the end, which is spot-checked. I first checked
`policy-example.yaml` and `risk-catalog-example.yaml` by hand with `cue vet`, then ran all the commands below again.

The Risk Catalog guide is filed as gemaraproj/website issue #101. Website issue #94 already notes the Policy half.

### YAML files

```powershell
.\gemara-check.exe examples "$T\website\how-to" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\website\how-to" --schema "$T\gemara-main"
```

| File in `how-to` | v1.6.0 | main |
|---|---|---|
| `control-catalog\control-catalog.yaml` | PASS | PASS |
| `guidance-catalog\guidance-example.yaml` | PASS | PASS |
| `mapping-document\mapping-document.yaml` | PASS | PASS |
| `policy\policy-example.yaml` | PASS | **FAIL** |
| `risk-catalog\risk-catalog-example.yaml` | PASS | **FAIL** |
| `threat-assessment\capabilities.yaml` | PASS | PASS |
| `threat-assessment\threat-catalog.yaml` | PASS | PASS |
| 7 files ending in `.old-url.yaml` | FAIL | FAIL |

These files say `gemara-version: "1.6.0"`, and they all pass on v1.6.0.

Raw error for `policy\policy-example.yaml` on main:

```
#Policy.contacts.responsible.0: conflicting values string and {name:"Platform Engineering",affiliation:"Engineering",email:"platform@example.com"} (mismatched types string and struct):
    $T\gemara-main\entities.cue:78:16
    $T\gemara-main\policy.cue:16:16
```

Raw error for `risk-catalog\risk-catalog-example.yaml` on main:

```
#RiskCatalog.risks.0.owner.responsible.0: conflicting values string and {name:"Platform Engineering",affiliation:"Engineering"} (mismatched types string and struct):
    $T\gemara-main\entities.cue:78:16
    $T\gemara-main\riskcatalog.cue:22:11
    $T\gemara-main\riskcatalog.cue:127:10
```

There may be more errors in these files. The tool can stop before listing all of them.

The `.old-url.yaml` files are not Gemara documents. Their own comment says they copy the real file when the
website is built. So I do not count them as broken examples. All 7 give this error on both versions, with their
own file name in the last line:

```
reading metadata.type: [10:2] unexpected directive value. document not started
   7 | layout: null
   8 | sitemap: false
   9 | ---
> 10 | {% include_relative control-catalog.yaml %}
        ^
```

The 7 files are `control-catalog\control-catalog`, `guidance-catalog\guidance-example`,
`mapping-document\mapping-document`, `policy\policy-example`, `risk-catalog\risk-catalog-example`,
`threat-assessment\capabilities` and `threat-assessment\threat-catalog`, each with `.old-url.yaml` added.

### YAML inside the Markdown pages

The tutorials folder has no YAML files, so this gives `no YAML files found` and exit code 2:

```powershell
.\gemara-check.exe examples "$T\website\tutorials" --schema .\testdata\schema-v1.6.0
```

The pages have whole documents in their text. This copies them into files. Each row has the page, the first
line of the YAML, and the new file name:

```powershell
New-Item -ItemType Directory -Force "$T\snippets" | Out-Null
$snippets = @(
  @("how-to\control-catalog\index.md", 227, "control-catalog.yaml"),
  @("how-to\guidance-catalog\index.md", 175, "guidance-catalog.yaml"),
  @("how-to\mapping-document\index.md", 155, "mapping-document.yaml"),
  @("how-to\policy\index.md", 260, "policy.yaml"),
  @("how-to\risk-catalog\index.md", 166, "risk-catalog.yaml"),
  @("how-to\threat-assessment\index.md", 193, "threat-capabilities.yaml"),
  @("how-to\threat-assessment\index.md", 234, "threat-catalog.yaml"),
  @("tutorials\first-control-catalog\index.md", 40, "first-control-catalog.yaml")
)
foreach ($s in $snippets) {
  $lines = [IO.File]::ReadAllLines("$T\website\$($s[0])")
  $end = $s[1] - 1
  while ($lines[$end].Trim() -ne '```') { $end++ }
  [IO.File]::WriteAllLines("$T\snippets\$($s[2])", $lines[($s[1] - 1)..($end - 1)])
}
.\gemara-check.exe examples "$T\snippets" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\snippets" --schema "$T\gemara-main"
```

All 8 pass on v1.6.0. On main 6 pass, and `policy.yaml` and `risk-catalog.yaml` fail. Their raw errors are
the same as the two above. The other YAML blocks in the pages are parts of documents, so I did not check them.

### Both versions in one run

```powershell
.\gemara-check.exe drift "$T\website\how-to" --from .\testdata\schema-v1.6.0 --to "$T\gemara-main"
```

`policy\policy-example.yaml` and `risk-catalog\risk-catalog-example.yaml` are `REGRESSED`, the other 5 real
files are `SAME-PASS` and the 7 `.old-url.yaml` files are `SAME-FAIL`.

### Second check

I also ran the normal `cue` tool (v0.15.4) on the 7 real files and the 8 copied documents, on both versions.
It agreed on pass or fail in all 30 cases. Both use the same CUE code, so this checks my tool and not CUE
itself. For example, from the folder `$T\gemara-main`:

```powershell
cue vet -c -d '#Policy' . "$T\website\how-to\policy\policy-example.yaml"
```

Spot-checked by the author: 4 of 30 cases, pass or fail agreed in all 4.

In one of them, `risk-catalog-example.yaml` on main, `cue` reported 2 errors, for `owner.accountable.0` and
`owner.responsible.0`. `gemara-check` reported only one of them, the `owner.responsible.0` error shown above. This is
an example of how `examples` can hide errors.

## 4. gemara-ai skills

```powershell
.\gemara-check.exe examples "$T\gemara-ai\skills" --schema .\testdata\schema-v1.6.0
```

```
error: no YAML files found in $T\gemara-ai\skills
```

Reproduced by the author.

The skills have YAML only as templates inside Markdown, with placeholders such as `{from user}`. A template
cannot be checked until someone fills it in. I only did that for the three templates in #28, see below. So I
do not know if the templates in the other skills are right.

## 5. Templates from pull request #28

```powershell
.\gemara-check.exe examples .\testdata\issue-28 --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples .\testdata\issue-28-fixed --schema .\testdata\schema-v1.6.0
```

Reproduced by the author, on v1.6.0 and on main.

All unfixed documents fail, all fixed ones pass. First line of each error:

| File in `testdata\issue-28` | Error |
|---|---|
| `imports.yaml` | `#Policy.imports.policies.0.url: field not allowed` |
| `risks.yaml` | `reading metadata.type: [42:9] mapping key "reference-id" already defined at [41:9]` |
| `adherence.yaml` | `#Policy.adherence."evaluation-methods".0.executor.type: 3 errors in empty disjunction` |
| `adherence-enforcement.yaml` | `#Policy.adherence."enforcement-methods".0.type: 2 errors in empty disjunction` |

On main, the fixed documents fail too, with
`#Policy.contacts.responsible.0: conflicting values string and {name:"Platform Team"}`.

```powershell
.\gemara-check.exe drift .\testdata\issue-28-fixed --from .\testdata\schema-v1.6.0 --to "$T\gemara-main"
```

All 3 files are `REGRESSED`, each with this error.

## 6. Validation time for an EvaluationLog

Reproduced by the author, in a single run. My own middle times are at the end of this section.

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare "$T\gemara-main" --sizes "25,50,100,200"
```

Each document has one evaluation and the given number of assessments, with two evidence items each. Every time
is for one validation, and each size ran 5 times. Laptop: Intel Core i5-1235U, Go 1.27.5, CUE v0.15.4. Other
programs were not closed.

Run 1:

| Schema | Assessments | Fastest | Middle | Slowest |
|---|---|---|---|---|
| v1.6.0 | 25 | 25.8 ms | 32.4 ms | 36.4 ms |
| v1.6.0 | 50 | 79.9 ms | 95.1 ms | 126.6 ms |
| v1.6.0 | 100 | 129.3 ms | 143.5 ms | 150.7 ms |
| v1.6.0 | 200 | 249.3 ms | 275.7 ms | 369.4 ms |
| main | 25 | 106.3 ms | 113.1 ms | 140.8 ms |
| main | 50 | 323.3 ms | 331.8 ms | 379.8 ms |
| main | 100 | 1725.2 ms | 1811.0 ms | 2366.7 ms |
| main | 200 | 10731.1 ms | 12478.6 ms | 15629.8 ms |

Run 2, the same command:

| Schema | Assessments | Fastest | Middle | Slowest |
|---|---|---|---|---|
| v1.6.0 | 25 | 22.9 ms | 25.7 ms | 29.1 ms |
| v1.6.0 | 50 | 48.5 ms | 57.5 ms | 62.0 ms |
| v1.6.0 | 100 | 117.0 ms | 134.1 ms | 136.2 ms |
| v1.6.0 | 200 | 219.1 ms | 253.3 ms | 266.9 ms |
| main | 25 | 68.3 ms | 73.1 ms | 85.3 ms |
| main | 50 | 254.4 ms | 257.9 ms | 264.0 ms |
| main | 100 | 1328.4 ms | 1421.3 ms | 1792.1 ms |
| main | 200 | 11888.8 ms | 13135.9 ms | 24326.8 ms |

Run 3, with main first, to see if the order matters:

```powershell
.\gemara-check.exe bench "$T\gemara-main" --compare .\testdata\schema-v1.6.0 --sizes "25,50,100,200"
```

| Schema | Assessments | Fastest | Middle | Slowest |
|---|---|---|---|---|
| main | 25 | 65.0 ms | 67.4 ms | 73.4 ms |
| main | 50 | 313.2 ms | 380.3 ms | 430.8 ms |
| main | 100 | 1812.1 ms | 1910.9 ms | 2093.1 ms |
| main | 200 | 10226.6 ms | 12779.7 ms | 12830.9 ms |
| v1.6.0 | 25 | 19.1 ms | 24.0 ms | 30.3 ms |
| v1.6.0 | 50 | 49.4 ms | 51.5 ms | 52.2 ms |
| v1.6.0 | 100 | 88.5 ms | 102.7 ms | 110.6 ms |
| v1.6.0 | 200 | 196.2 ms | 211.9 ms | 231.2 ms |

What the data shows: on main, going from 100 to 200 assessments made the middle time 6.7 to 9.2 times longer.
On v1.6.0 it was 1.9 to 2.1 times longer.

What it does not show: which rule takes the time. I only timed the whole schema. Gemara issue #761 says it is
the evidence-ID reuse check. Other computers were not tested. Section 7 has other document shapes.

My own run, a single run of the first command. Middle times only:

| Schema | 25 | 50 | 100 | 200 |
|---|---|---|---|---|
| v1.6.0 | 25.1 ms | 43.6 ms | 73.6 ms | 156.1 ms |
| main | 58.0 ms | 215.8 ms | 1339.9 ms | 9599.9 ms |

Main was slower at every size. From 100 to 200 assessments, the middle time grew 7.2 times on main and 2.1 times
on v1.6.0, inside the ranges above.

## 7. How validation time grows with document size

### Cause of the slow AuditLog

Reproduced by the author.

The slow part is the evidence-ID reuse check in `auditlog.cue`. It is the same problem as gemara issue #761, which
is about the EvaluationLog. The check does its work for every evidence ID, even when the ID is used only once. An
`if len(occurrences) > 1` guard skips those IDs. With the guard, the slowdown is gone.

Time to validate one AuditLog, in my runs:

| Schema | 50 results | 100 results | 200 results |
|---|---|---|---|
| main | 0.34 s | 1.93 s | 12.11 s |
| main with the guard | 0.15 s | 0.26 s | 0.23 s |

These times came from a Python script, `scripts/audit_scaling.py`. I ran it from the gemara folder, first on main and
then with the guard edited into `auditlog.cue`. The guard is only in my own test copy, not in gemara main at 879a71c.

Both scripts in `scripts/` must be run from a gemara checkout, with `cue` (v0.15.4) on PATH. To time the AuditLog at
50, 100 and 200 results:

```powershell
cd C:\Users\rishi\gemara
python C:\Users\rishi\gemara-check\scripts\audit_scaling.py
```

It leaves `audit_50.yaml`, `audit_100.yaml` and `audit_200.yaml` in `scripts/`. They can be deleted.

`scripts/scaling_ratio.py` compares two sizes of a GuidanceCatalog, a Policy, an EvaluationLog and an AuditLog, and
prints the ratio of the times:

```powershell
cd C:\Users\rishi\gemara
python C:\Users\rishi\gemara-check\scripts\scaling_ratio.py
```

On main it can take several minutes. No table here comes from it. It mentions `fixes-for-762.diff`, which is in
`scripts/`. The diff changes `auditlog.cue`, `evaluationlog.cue`, `guidancecatalog.cue` and `policy.cue`.

### The same check with a command

Reproduced by the author, in a single run with sizes 50 and 100. My own times are at the end of this section.

This makes a second copy of main, adds the guard to `auditlog.cue` and times both copies. `$T` is set up as above:

```powershell
Expand-Archive -Force "$T\gemara-main.zip" "$T\gemara-guard"
$file = "$T\gemara-guard\auditlog.cue"
$old = 'for id, occurrences in _evidenceByID {'
$new = 'for id, occurrences in _evidenceByID if len(occurrences) > 1 {'
[IO.File]::WriteAllText($file, [IO.File]::ReadAllText($file).Replace($old, $new))
.\gemara-check.exe scaling "$T\gemara-main" --small 50 --large 100
.\gemara-check.exe scaling "$T\gemara-guard" --small 50 --large 100
.\gemara-check.exe scaling "$T\gemara-guard" --small 100 --large 200
```

The first two `scaling` commands took 14 to 23 seconds each, the last one 64 seconds. The first two were run twice:

| Schema | Run | Shape | Sizes | Small | Large | Ratio |
|---|---|---|---|---|---|---|
| main | 1 | EvaluationLog with evidence | 50, 100 | 479.7 ms | 2915.3 ms | 6.08 above threshold |
| main | 1 | AuditLog with evidence | 50, 100 | 645.9 ms | 3346.3 ms | 5.18 above threshold |
| main | 1 | EvaluationLog with one long evidence list | 50, 100 | 96.1 ms | 340.3 ms | 3.54 above threshold |
| main | 2 | EvaluationLog with evidence | 50, 100 | 285.5 ms | 2932.1 ms | 10.27 above threshold |
| main | 2 | AuditLog with evidence | 50, 100 | 288.6 ms | 1780.3 ms | 6.17 above threshold |
| main | 2 | EvaluationLog with one long evidence list | 50, 100 | 60.2 ms | 296.1 ms | 4.92 above threshold |
| with the guard | 1 | EvaluationLog with evidence | 50, 100 | 319.6 ms | 2480.2 ms | 7.76 above threshold |
| with the guard | 1 | AuditLog with evidence | 50, 100 | 79.6 ms | 308.7 ms | 3.88 above threshold |
| with the guard | 1 | EvaluationLog with one long evidence list | 50, 100 | 275.2 ms | 1191.1 ms | 4.33 above threshold |
| with the guard | 2 | EvaluationLog with evidence | 50, 100 | 244.3 ms | 4213.3 ms | 17.25 above threshold |
| with the guard | 2 | AuditLog with evidence | 50, 100 | 143.4 ms | 253.1 ms | 1.76 |
| with the guard | 2 | EvaluationLog with one long evidence list | 50, 100 | 123.9 ms | 358.5 ms | 2.89 |
| with the guard | 1 | EvaluationLog with evidence | 100, 200 | 4839.8 ms | 34661.0 ms (1 run) | 7.16 above threshold |
| with the guard | 1 | AuditLog with evidence | 100, 200 | 261.8 ms | 554.0 ms | 2.12 |
| with the guard | 1 | EvaluationLog with one long evidence list | 100, 200 | 693.0 ms | 3553.7 ms | 5.13 above threshold |

The AuditLog was much faster with the guard at every size. One guarded ratio was still above 3, but its times were
short, and short times move a lot. The two EvaluationLog shapes stayed slow, because this copy changes only
`auditlog.cue`. I did not run the AuditLog on main with 200 results here.

My own run, a single run with sizes 50 and 100:

| Schema | Shape | 50 | 100 | Ratio |
|---|---|---|---|---|
| main | AuditLog with evidence | 249.8 ms | 1556.9 ms | 6.23 above threshold |
| with the guard | AuditLog with evidence | 50.7 ms | 97.1 ms | 1.91 |

As before, the AuditLog was much faster with the guard. The EvaluationLog with evidence stayed slow in both copies,
with a ratio of 5.32 on main and 6.45 with the guard. Only the ratios were noted for it.

### Earlier runs

Reproduced by the author. These were done before the third shape was added, so the command now prints one
more row:

```powershell
.\gemara-check.exe scaling "$T\gemara-main" --small 50 --large 100
.\gemara-check.exe scaling .\testdata\schema-v1.6.0 --small 50 --large 100
```

Main, run 1:

| Shape | 50 | 100 | Ratio |
|---|---|---|---|
| EvaluationLog with evidence | 794.1 ms | 3107.5 ms | 3.91 above threshold |
| AuditLog with evidence | 499.6 ms | 4047.7 ms | 8.10 above threshold |

Main, run 2:

| Shape | 50 | 100 | Ratio |
|---|---|---|---|
| EvaluationLog with evidence | 530.2 ms | 3214.9 ms | 6.06 above threshold |
| AuditLog with evidence | 402.1 ms | 3333.1 ms | 8.29 above threshold |

v1.6.0, one run:

| Shape | 50 | 100 | Ratio |
|---|---|---|---|
| EvaluationLog with evidence | 73.8 ms | 106.8 ms | 1.45 |
| AuditLog with evidence | 44.6 ms | 92.0 ms | 2.06 |

My own run, with all three rows. Only the ratios are noted:

| Shape | main | v1.6.0 |
|---|---|---|
| EvaluationLog with evidence | 5.48 | 1.68 |
| AuditLog with evidence | 6.67 | 1.83 |
| EvaluationLog with one long evidence list | 3.80 | 1.75 |

As before, every ratio was above 3 on main and under 3 on v1.6.0.

These tables alone do not show which rule takes the time. The `EvaluationLog` ratio moved a lot between runs, so
its exact value means little.

## Unconfirmed

- The exact times in section 6. The pattern was the same in all three runs, but the times moved. For example,
  the middle time on main with 25 assessments was 113.1 ms, 73.1 ms and 67.4 ms.
