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

This matches my known result. Two runs gave identical reports. My old program, run again on the same files,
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

### Second check

I also ran the normal `cue` tool (v0.15.4) on the 7 real files and the 8 copied documents, on both versions.
It agreed on pass or fail in all 30 cases. For example, from the folder `$T\gemara-main`:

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

## Unconfirmed

Nothing from the runs above failed to reproduce.
