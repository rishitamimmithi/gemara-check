# Results I still have to reproduce

Everything in `STATUS.md`, `FINDINGS.md` and `site/` that is marked "Not yet reproduced by the author", shortest
first. The commands and expected results are copied from those notes, except where an item says otherwise.

When one gives the expected result, change its mark in `FINDINGS.md`, `STATUS.md` and `site/`.

| # | Result | Rough time | Status |
|---|---|---|---|
| 1 | Good and bad sample files | 5 seconds | Reproduced |
| 2 | Quick `bench` run | 2 seconds | Reproduced |
| 3 | gemara examples | 1 second | Reproduced |
| 4 | Website YAML files | 1 second | Reproduced |
| 5 | Website tutorials folder | 1 second | Reproduced |
| 6 | YAML inside the website pages | 1 second | Reproduced |
| 7 | Website files with `drift` | 1 second | Reproduced |
| 8 | Website files with the `cue` tool | 1 second per file | Spot-checked, 4 of 30 |
| 9 | gemara-ai skills | 1 second | Reproduced |
| 10 | Fixed #28 documents on main | 1 second | Reproduced |
| 11 | Coverage breakdown by kind of change | 1 second if `report.md` is there, else 3 to 4 minutes | Reproduced |
| 12 | `scaling` on main and v1.6.0 | 30 seconds | Reproduced |
| 13 | `scaling` with the AuditLog guard | 2 minutes, or 2.5 with the repeat | Reproduced, single run |
| 14 | Old coverage program gives the same totals | 3 to 4 minutes | Not yet, optional |
| 15 | EvaluationLog times | 4 to 5 minutes for all 3 runs | Reproduced, single run |

## Before you start

Use one PowerShell window for everything, because most commands need `$T`.

```powershell
cd C:\Users\rishi\gemara-check
go build ./cmd/gemara-check
$T = "$env:TEMP\gemara-research"
New-Item -ItemType Directory -Force $T | Out-Null
git clone https://github.com/gemaraproj/website.git "$T\website"
git -C "$T\website" checkout e6c81957759c3b7b4d1a8244bfa13096bd37616a
git -C C:\Users\rishi\gemara archive -o "$T\gemara-main.zip" 879a71c
Expand-Archive -Force "$T\gemara-main.zip" "$T\gemara-main"
git -C C:\Users\rishi\gemara-ai archive -o "$T\gemara-ai.zip" cb571a9
Expand-Archive -Force "$T\gemara-ai.zip" "$T\gemara-ai"
```

If `$T\website` is already there, `git clone` gives an error. That is fine, the next line still picks the right commit.

After any command, `$LASTEXITCODE` shows its exit code.

## Short checks

### 1. Good and bad sample files

```powershell
.\gemara-check.exe examples .\testdata\good --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
.\gemara-check.exe examples .\testdata\bad --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect 2 `PASS` and `0`, then 1 `FAIL` with `capabilities.0.id: incomplete value string` and `1`.

Time: about 5 seconds.

### 2. Quick bench run

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare .\testdata\schema-v1.6.0 --sizes "10,20"
```

Expect 4 rows. The times are different on every run.

Time: about 2 seconds.

### 3. gemara examples

```powershell
.\gemara-check.exe examples "$T\gemara-main\examples" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\gemara-main\examples" --schema "$T\gemara-main"
```

Expect both files to pass on both versions.

Time: about 1 second.

### 4. Website YAML files

I already reproduced the policy and risk catalog rows with `cue vet`. The other rows are still open.

```powershell
.\gemara-check.exe examples "$T\website\how-to" --schema .\testdata\schema-v1.6.0
.\gemara-check.exe examples "$T\website\how-to" --schema "$T\gemara-main"
```

| File in `how-to` | v1.6.0 | main |
|---|---|---|---|
| `control-catalog\control-catalog.yaml` | PASS | PASS |
| `guidance-catalog\guidance-example.yaml` | PASS | PASS |
| `mapping-document\mapping-document.yaml` | PASS | PASS |
| `policy\policy-example.yaml` | PASS | **FAIL** |
| `risk-catalog\risk-catalog-example.yaml` | PASS | **FAIL** |
| `threat-assessment\capabilities.yaml` | PASS | PASS |
| `threat-assessment\threat-catalog.yaml` | PASS | PASS |
| 7 files ending in `.old-url.yaml` | FAIL | FAIL |

On main, the errors for the policy and risk catalog files start with:

```
#Policy.contacts.responsible.0: conflicting values string and {name:"Platform Engineering",affiliation:"Engineering",email:"platform@example.com"} (mismatched types string and struct):
#RiskCatalog.risks.0.owner.responsible.0: conflicting values string and {name:"Platform Engineering",affiliation:"Engineering"} (mismatched types string and struct):
```

Each `.old-url.yaml` file gives
`reading metadata.type: [10:2] unexpected directive value. document not started` on both versions.

Time: about 1 second.

### 5. Website tutorials folder

```powershell
.\gemara-check.exe examples "$T\website\tutorials" --schema .\testdata\schema-v1.6.0
$LASTEXITCODE
```

Expect `no YAML files found` and `2`.

Time: about 1 second.

### 6. YAML inside the website pages

This copies the whole documents out of the pages, then checks them:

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

Expect all 8 to pass on v1.6.0. On main expect 6 to pass, and `policy.yaml` and `risk-catalog.yaml` to fail with the
same two errors as in item 4.

Time: about 1 second.

### 7. Website files with drift

```powershell
.\gemara-check.exe drift "$T\website\how-to" --from .\testdata\schema-v1.6.0 --to "$T\gemara-main"
```

Expect `REGRESSED` for `policy\policy-example.yaml` and `risk-catalog\risk-catalog-example.yaml`, `SAME-PASS` for the
other 5 real files and `SAME-FAIL` for the 7 `.old-url.yaml` files.

Time: about 1 second.

### 8. Website files with the cue tool

Do item 6 first. This needs `cue` v0.15.4.

```powershell
cd "$T\gemara-main"
cue vet -c -d '#Policy' . "$T\website\how-to\policy\policy-example.yaml"
cd C:\Users\rishi\gemara-check
```

Expect this one to fail, as in item 4.

The result to reproduce is bigger: `cue` agreed with `gemara-check` on pass or fail in all 30 cases. Those are the 7
real files from item 4 and the 8 copied documents from item 6, on both versions. The notes only have the one command
above. For the others, change the file and the definition after `-d`. For v1.6.0, run from `testdata\schema-v1.6.0`.

Time: about 1 second per file, so under a minute for all 30 plus the typing.

### 9. gemara-ai skills

```powershell
.\gemara-check.exe examples "$T\gemara-ai\skills" --schema .\testdata\schema-v1.6.0
```

Expect `error: no YAML files found in $T\gemara-ai\skills`, with the real path in place of `$T`.

Time: about 1 second.

### 10. Fixed #28 documents on main

```powershell
.\gemara-check.exe drift .\testdata\issue-28-fixed --from .\testdata\schema-v1.6.0 --to "$T\gemara-main"
```

Expect all 3 files to be `REGRESSED`, each with
`#Policy.contacts.responsible.0: conflicting values string and {name:"Platform Team"}`.

Time: about 1 second.

### 11. Coverage breakdown by kind of change

I already reproduced the totals. The breakdown is still open. It can be counted from the `report.md` of that run.
The notes have no command for the counting, so this one is new:

```powershell
$section = ''
Get-Content report.md | ForEach-Object {
  if ($_ -match '^### (\w+)') { $section = $Matches[1] }
  elseif ($_ -match '^- line \d+, ([\w-]+):') { "$section $($Matches[1])" }
} | Group-Object | Sort-Object Name | Format-Table Count, Name -AutoSize
```

| Kind of change | Survived | Invalid |
|---|---|---|---|
| optional | 206 | 0 |
| allow-empty | 88 | 0 |
| drop-rule | 18 | 30 |
| drop-hidden | 10 | 0 |
| open-enum | 9 | 0 |
| drop-regex | 1 | 0 |

Kinds with a count of 0 are not printed.

Time: about 1 second. If `report.md` is missing, make it first. That takes 3 to 4 minutes:

```powershell
.\gemara-check.exe coverage "$T\gemara-main" --output report.md
```

### 12. scaling on main and v1.6.0

```powershell
.\gemara-check.exe scaling "$T\gemara-main" --small 50 --large 100
.\gemara-check.exe scaling .\testdata\schema-v1.6.0 --small 50 --large 100
```

| Schema | Run | Shape | 50 | 100 | Ratio |
|---|---|---|---|---|---|
| main | 1 | EvaluationLog with evidence | 794.1 ms | 3107.5 ms | 3.91 above threshold |
| main | 1 | AuditLog with evidence | 499.6 ms | 4047.7 ms | 8.10 above threshold |
| main | 2 | EvaluationLog with evidence | 530.2 ms | 3214.9 ms | 6.06 above threshold |
| main | 2 | AuditLog with evidence | 402.1 ms | 3333.1 ms | 8.29 above threshold |
| v1.6.0 | 1 | EvaluationLog with evidence | 73.8 ms | 106.8 ms | 1.45 |
| v1.6.0 | 1 | AuditLog with evidence | 44.6 ms | 92.0 ms | 2.06 |

The times will not match exactly. Look for ratios above 3 on main and under 3 on v1.6.0. The command now prints one
more row, `EvaluationLog with one long evidence list`, which was added after these runs.

Time: about 30 seconds. Run the first command again for the second run on main.

## Long checks

Close other programs first, because a busy computer changes the times.

### 13. scaling with the AuditLog guard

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

The times will not match exactly. Look at the AuditLog row: it should be much faster with the guard. The EvaluationLog
rows stay slow, so the exit code is still 1.

Reproduced by the author, in a single run with sizes 50 and 100. AuditLog with evidence: 249.8 ms to 1556.9 ms on
main, ratio 6.23, and 50.7 ms to 97.1 ms with the guard, ratio 1.91. EvaluationLog with evidence stayed slow in both,
with ratios of 5.32 and 6.45.

Time: about 2 minutes. The first two `scaling` commands took 14 to 23 seconds each and the last one 64 seconds. Run the
first two again for run 2, which adds about 40 seconds.

### 14. Old coverage program gives the same totals

Not yet reproduced. This one is optional.

`FINDINGS.md` says my old program gave the same totals, but not how to run it. These commands follow its own README.
I changed the output name so that the old `result.txt` is kept:

```powershell
cd C:\Users\rishi\Downloads\mutation-probe
go mod tidy
go run . "$T\gemara-main" > result-again.txt
Get-Content result-again.txt -Tail 1
cd C:\Users\rishi\gemara-check
```

Expect `killed=172 pendingonly=0 invalid=30`, the same totals as `coverage`. The notes also say that the 332 surviving and
30 invalid changes are the same ones, but there is no command for comparing the two lists.

Time: 3 to 4 minutes. The README says about 3.

### 15. EvaluationLog times

Runs 1 and 2 are the first command, run twice. Run 3 has main first:

```powershell
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare "$T\gemara-main" --sizes "25,50,100,200"
.\gemara-check.exe bench .\testdata\schema-v1.6.0 --compare "$T\gemara-main" --sizes "25,50,100,200"
.\gemara-check.exe bench "$T\gemara-main" --compare .\testdata\schema-v1.6.0 --sizes "25,50,100,200"
```

The middle times from the notes. The fastest and slowest are in section 6 of `FINDINGS.md`:

| Schema | Assessments | Run 1 | Run 2 | Run 3 |
|---|---|---|---|---|
| v1.6.0 | 25 | 32.4 ms | 25.7 ms | 24.0 ms |
| v1.6.0 | 50 | 95.1 ms | 57.5 ms | 51.5 ms |
| v1.6.0 | 100 | 143.5 ms | 134.1 ms | 102.7 ms |
| v1.6.0 | 200 | 275.7 ms | 253.3 ms | 211.9 ms |
| main | 25 | 113.1 ms | 73.1 ms | 67.4 ms |
| main | 50 | 331.8 ms | 257.9 ms | 380.3 ms |
| main | 100 | 1811.0 ms | 1421.3 ms | 1910.9 ms |
| main | 200 | 12478.6 ms | 13135.9 ms | 12779.7 ms |

The times will not match exactly. Look for the pattern: main is slower at every size. From 100 to 200 assessments, the
middle time grew 6.7 to 9.2 times on main and 1.9 to 2.1 times on v1.6.0.

Time: about 1.5 minutes per command, so 4 to 5 minutes for all three. I worked this out from the times above.

Reproduced by the author, in a single run of the first command. Middle times at 25, 50, 100 and 200 assessments:
v1.6.0 25.1, 43.6, 73.6 and 156.1 ms, main 58.0, 215.8, 1339.9 and 9599.9 ms. From 100 to 200, main grew 7.2 times
and v1.6.0 2.1 times.

## No command in the notes

`STATUS.md` says `cue vet` showed more errors than `examples` for `testdata\issue-28\adherence.yaml`. It gives no
command or output, so there is nothing exact to compare with.
