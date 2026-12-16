# Findings

Every command below is for Windows PowerShell, run from `C:\Users\rishi\gemara-check` after
`go build ./cmd/gemara-check`. All runs were done on 2026-12-16 on my laptop, one after the other.
"Reproduced" means a second run gave exactly the same output on the same machine. Nobody else has checked
these yet.

| # | Question | Result | Reproduced |
|---|---|---|---|
| 1 | Does `coverage` match my known numbers on gemara main? | Yes, exactly | Yes |
| 2 | Do the gemara examples validate? | Yes, on v1.6.0 and on main | Yes |
| 3 | Do the website examples validate? | Yes on v1.6.0. Policy and risk catalog fail on main | Yes |
| 4 | Do the gemara-ai skills validate? | Not answered, they have no whole documents | Yes (no files found) |
| 5 | Do the templates from pull request #28 fail? | Yes on v1.6.0, and the fixed ones pass | Yes |
| 6 | How long does an EvaluationLog take to validate? | Main was slower than v1.6.0 at every size | Same pattern in 3 runs, times differ |
| 7 | Does the time grow faster than the document? | On main, yes, for both shapes tried. Not on v1.6.0 | Main: over 3 in 2 runs, ratios differ. v1.6.0: 1 run |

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

The surviving changes are not triaged. I do not know how many are missing tests.

## 2. gemara examples

```powershell
.\gemara-check.exe examples "$T\gemara-main\examples" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\gemara-main\examples" --schema "$T\gemara-main"
```

Both files pass on both versions.

## 3. Website guides and tutorials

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

## 4. gemara-ai skills

```powershell
.\gemara-check.exe examples "$T\gemara-ai\skills" --schema .\testdata\schema-v1.6.0
```

```
error: no YAML files found in $T\gemara-ai\skills
```

The skills have YAML only as templates inside Markdown, with placeholders such as `{from user}`. A template
cannot be checked until someone fills it in. I only did that for the three templates in #28, see below. So I
do not know if the templates in the other skills are right.

## 5. Templates from pull request #28

```powershell
.\gemara-check.exe examples .\testdata\issue-28 --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples .\testdata\issue-28-fixed --schema .\testdata\schema-v1.6.0
```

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

What it does not show: which rule takes the time. I only timed the whole schema. Other document shapes and
other computers were not tested.

## 7. How validation time grows with document size

`$T` is set up as above.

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

What it does not show: which rule takes the time. The `EvaluationLog` ratio moved a lot between runs, so its
exact value means little.

## Unconfirmed

- The exact times in section 6. The pattern was the same in all three runs, but the times moved. For example,
  the middle time on main with 25 assessments was 113.1 ms, 73.1 ms and 67.4 ms.
