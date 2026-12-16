# Triage of 20 surviving changes

This is a sample of 20 of the 332 changes that survived in `report.md`, the coverage run on gemara main
`879a71c`. A survived change loosens one schema rule, and no fixture notices. That can mean a missing
test, or a change that makes no difference to what the schema accepts. This file tries to tell the two apart
for a spread of cases. It is not a full triage.

I ran 5 of the 20 myself with the blocks in "Check it yourself" (cases 2, 12, 16, 17 and 18), and they are
marked **Checked by the author**. The other 15 are marked **Not yet checked by the author**. None of those 15 is a
finding until I reproduce it myself (see the rules in `FINDINGS.md`).

## How the sample was picked

Spread across 12 of the 18 schema files and across all six kinds, roughly in proportion to how often each kind
survived, with the rare kinds over-sampled:

| Kind | Survived in report.md | In this sample |
|---|---|---|
| optional | 206 | 7 |
| allow-empty | 88 | 4 |
| drop-rule | 18 | 3 |
| drop-hidden | 10 | 2 |
| open-enum | 9 | 3 |
| drop-regex | 1 | 1 |

## How each example was checked

For each change, a copy of the gemara `879a71c` schema was made with only that one change applied, the
same way `gemara-check coverage` changes it. The example document was then validated twice:

```powershell
.\gemara-check.exe examples --schema "$T\gemara-main" <folder with the example>
.\gemara-check.exe examples --schema <copy with the one change> <folder with the example>
```

"Quick run" in each entry gives the two results. These runs were done once, in a throwaway folder, and have
not been repeated by me yet. Case 3 could not be checked this way (see there), so it was checked with
`cue vet` v0.15.4 against `#ControlCatalog` directly.

Most examples are a small change to one of the base documents in the appendix. Each base document passes on
`879a71c`.

## Summary

| # | File:line | Kind | Guess | Checked by the author |
|---|---|---|---|---|
| 1 | policy.cue:16 | optional | makes no difference | not yet |
| 2 | controlcatalog.cue:45 | optional | missing test | yes |
| 3 | controlcatalog.cue:14 | optional | makes no difference | not yet |
| 4 | controlcatalog.cue:96 | drop-rule | missing test | not yet |
| 5 | evaluationlog.cue:91 | optional | missing test | not yet |
| 6 | entities.cue:20 | optional | missing test | not yet |
| 7 | entities.cue:73 | drop-regex | missing test | not yet |
| 8 | metadata.cue:36 | optional | missing test | not yet |
| 9 | enforcementlog.cue:21 | optional | makes no difference | not yet |
| 10 | auditlog.cue:29 | allow-empty | missing test | not yet |
| 11 | guidancecatalog.cue:97 | allow-empty | missing test | not yet |
| 12 | mappingdocument.cue:49 | allow-empty | makes no difference | yes |
| 13 | policy.cue:95 | allow-empty | missing test | not yet |
| 14 | collections.cue:31 | drop-rule | missing test | not yet |
| 15 | policy.cue:32 | drop-rule | missing test | not yet |
| 16 | auditlog.cue:109 | drop-hidden | missing test | yes |
| 17 | riskcatalog.cue:57 | drop-hidden | missing test | yes |
| 18 | auditlog.cue:128 | open-enum | missing test | yes |
| 19 | mappingdocument.cue:95 | open-enum | missing test | not yet |
| 20 | policy.cue:277 | open-enum | missing test | not yet |

16 look like missing tests and 4 look like they make no difference. Of the 5 I checked, 4 are missing tests
(2, 16, 17, 18) and 1 makes no difference (12). None of the 20 is "covered by excludes".
`coverage` does not read `cue-excludes`, so a change that only an excludes line would notice shows up as
survived. `fixtures.yaml` has 7 `cue-excludes` entries, all about error messages for evidence and mapping
references (`invalid right-hand value`, `invalid left-hand value`,
`not declared in metadata.mapping-references`). With each of the 20 changes, those 7 fixtures were run with
`cue vet -E -c -d '#AuditLog'` (or `'#EvaluationLog'`). None of them printed its excluded text, and all 7 still
failed. `cue vet -E` is close to, but not the same as, the all-errors check in `test/manifest_test.go`.

Three of the four "makes no difference" cases (1, 9, 12) have the same shape: the same requirement is written
twice in the schema, so loosening one copy changes nothing. That also means the coverage report counts some
rules that can never be caught one at a time.

## The 20 changes

### 1. policy.cue:16, optional

Changed rule: `contacts: #RACI` becomes `contacts?: #RACI`.

What the rule stops: a policy with no `contacts` block (no responsible or accountable roles).

Example: `base-policy.yaml` with the three `contacts` lines removed. **None found** that the change lets
through.

Quick run: FAIL on `879a71c`, still FAIL with the change. The error changes from
`#Policy.contacts.responsible.0: incomplete value string` to
`#Policy: cannot reference optional field: contacts`. The role check below it (policy.cue:28) reads
`contacts.responsible` whenever `stakeholders.roles` is non-empty, and `stakeholders.roles` must always be
non-empty, so `contacts` stays required.

Fixtures: no fixture leaves out `contacts`. cue-excludes: no.

Guess: **makes no difference** (only the error text changes). Not yet checked by the author.

### 2. controlcatalog.cue:45, optional

Changed rule: `title: string` (on `#Control`) becomes `title?: string`.

What the rule stops: a control with no title.

Example: `base-cc.yaml` with the control's `title:` line removed:

```yaml
controls:
  - id: C-1
    group: dp
    objective: Stored data is encrypted.
    assessment-requirements:
      - id: C-1.AR1
        text: The system MUST encrypt data at rest.
        applicability: [prod]
```

Quick run: FAIL on `879a71c` (`controls.0.title: incomplete value string`), PASS with the change.

Fixtures: none for a control without a title. There are matching fixtures for guidelines
(`guideline missing required title`) and risks (`risk missing required title`). cue-excludes: no.

Guess: **missing test**. **Checked by the author** (case3 in "Check it yourself"): FAIL unchanged, PASS
changed.

### 3. controlcatalog.cue:14, optional

Changed rule: `metadata: type: "ControlCatalog"` becomes `metadata?: type: "ControlCatalog"`.

What the rule stops: a control catalog whose `metadata.type` is something other than `ControlCatalog`.

Example: `base-cc.yaml` with `type: Lexicon` in metadata. **None found.**

Quick run: `gemara-check examples` cannot test this, because `DetectType` reads `type: Lexicon` and validates
against `#Lexicon` instead. With `cue vet -c -d '#ControlCatalog'` (v0.15.4) the document is rejected with and
without the change (`metadata.type: conflicting values`). `#Catalog` already requires `metadata`
(collections.cue:15), so making it optional here changes nothing, and the `"ControlCatalog"` value still
applies.

Fixtures: none for a control catalog. The same rule is tested for capability catalogs
(`capability metadata with a type belonging to another artifact`). cue-excludes: no.

Guess: **makes no difference**. Not yet checked by the author.

### 4. controlcatalog.cue:96, drop-rule

Changed rule: removes `if state == "Retired" { recommendation?: _|_ }` from `#AssessmentRequirement`.

What the rule stops: a retired assessment requirement that still carries a `recommendation`.

Example: `base-cc.yaml` with two lines added to the assessment requirement:

```yaml
      - id: C-1.AR1
        text: The system MUST encrypt data at rest.
        applicability: [prod]
        state: Retired
        recommendation: Use AES-256.
```

Quick run: FAIL on `879a71c` (`explicit error (_|_ literal) in source`), PASS with the change.

Fixtures: none for assessment requirements. The guideline version has one (`retired guideline with
recommendations`). cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 5. evaluationlog.cue:91, optional

Changed rule: `result: #Result` (on `#ControlEvaluation`) becomes `result?: #Result`.

What the rule stops: a control evaluation with no result.

Example: `base-eval.yaml` with the evaluation's `result: Not Run` line removed (the log-level `result` and the
assessment's `result` stay).

Quick run: FAIL on `879a71c` (`evaluations.0.result: incomplete value`), PASS with the change.

Fixtures: none. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 6. entities.cue:20, optional

Changed rule: `type: #EntityType` (on `#Entity`) becomes `type?: #EntityType`.

What the rule stops: an actor or resource (author, party, target) with no type (Human, Group, Software,
Software Assisted).

Example:

```yaml
metadata:
  id: lex-1
  type: Lexicon
  gemara-version: "1.1.0"
  description: Tiny lexicon
  author:
    id: me
    name: Me
title: Tiny lexicon
terms:
  - id: sbom
    title: SBOM
    definition: Software bill of materials.
```

Quick run: FAIL on `879a71c` (`metadata.author.type: incomplete value`), PASS with the change.

Fixtures: none. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 7. entities.cue:73, drop-regex

Changed rule: `#Email: =~"^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}$"` becomes `#Email: string`.

What the rule stops: a contact email that is not shaped like an email address.

Example: `base-lexicon.yaml` with a contact on the author:

```yaml
  author:
    id: me
    name: Me
    type: Human
    contact:
      name: Me
      email: not-an-email
```

Quick run: FAIL on `879a71c` (`out of bound =~"^[A-Za-z0-9._%+-]+@..."`), PASS with the change.

Fixtures: none. Every email in `test/test-data` and `examples` is a valid address. cue-excludes: no.

Guess: **missing test**. This was the only drop-regex survivor in the whole run. Not yet checked by the author.

### 8. metadata.cue:36, optional

Changed rule: `"gemara-version": string` becomes `"gemara-version"?: string`.

What the rule stops: a document that does not say which Gemara version it follows.

Example:

```yaml
metadata:
  id: lex-1
  type: Lexicon
  description: Tiny lexicon
  author:
    id: me
    name: Me
    type: Human
title: Tiny lexicon
terms:
  - id: sbom
    title: SBOM
    definition: Software bill of materials.
```

Quick run: FAIL on `879a71c` (`metadata."gemara-version": incomplete value string`), PASS with the change.

Fixtures: none. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 9. enforcementlog.cue:21, optional

Changed rule: inside `if disposition == "Clear"`, `[...{result: "Passed"}]` becomes
`[...{result?: "Passed"}]`.

What the rule stops: an enforcement log with disposition `Clear` that cites an assessment whose result is not
`Passed`.

Example: gemara's own `test/test-data/bad-enforcement-clear-failed.yaml`. **None found.**

Quick run: FAIL on `879a71c`, still FAIL with the change (`assessments.0.result: 3 errors in empty
disjunction`). `#AssessmentFinding` already requires `result` (enforcementlog.cue:65), so the optional
`result?: "Passed"` still has to match. The reverse also holds: line 65 `result: #Result` also survived,
because this rule keeps `result` required for Clear logs. Only loosening both would let a finding without a
result through.

Fixtures: `clear disposition with failed assessment` tests this rule, and still catches it with the change.
cue-excludes: no.

Guess: **makes no difference**. Not yet checked by the author.

### 10. auditlog.cue:29, allow-empty

Changed rule: `results: [#AuditResult, ...#AuditResult]` becomes `results: [...#AuditResult]`.

What the rule stops: an audit log with an empty results list.

Example: `base-audit.yaml` with the `results` block replaced by `results: []`.

Quick run: FAIL on `879a71c` (`results: incompatible list lengths (0 and 2)`), PASS with the change.

Fixtures: `audit log missing summary criteria and results` leaves `results` out entirely, and its
`cue-error` only matches `summary`. Nothing tests `results: []`. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 11. guidancecatalog.cue:97, allow-empty

Changed rule: `statements?: [#Statement, ...#Statement]` becomes `statements?: [...#Statement]`.

What the rule stops: a guideline with `statements: []` (if statements are listed, there must be at least one).

Example: `base-guidance.yaml` with `    statements: []` added to `GL-1`.

Quick run: FAIL on `879a71c` (`guidelines.0.statements: incompatible list lengths`), PASS with the change.

Fixtures: none for statements. The same pattern is tested for recommendations
(`guideline with empty recommendations list`). cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 12. mappingdocument.cue:49, allow-empty

Changed rule: in `#_MappingStrict`, `targets: [#MappingTarget, ...#MappingTarget]` becomes
`targets: [...#MappingTarget]`.

What the rule stops: a mapping whose relationship is not `no-match` but whose `targets` list is empty.

Example: `base-mapping.yaml` with `targets: []`. **None found.**

Quick run: FAIL on `879a71c`, still FAIL with the change (`mappings.0.targets: incompatible list lengths`).
`#Mapping` itself declares `targets?: [#MappingTarget, ...#MappingTarget]` (mappingdocument.cue:83), which
still forbids an empty list.

Fixtures: `mapping missing targets for non-no-match relationship` leaves `targets` out, which the change does
not affect. cue-excludes: no.

Guess: **makes no difference**. **Checked by the author** (case5 in "Check it yourself"): FAIL on both. The
rule is written twice, at mappingdocument.cue lines 49 and 83, so loosening one copy changes nothing.

### 13. policy.cue:95, allow-empty

Changed rule: `mitigated?: [#MitigatedRisk, ...#MitigatedRisk]` becomes `mitigated?: [...#MitigatedRisk]`.

What the rule stops: a policy with `risks: mitigated: []`.

Example: `base-policy.yaml` plus:

```yaml
risks:
  mitigated: []
```

Quick run: FAIL on `879a71c` (`risks.mitigated: incompatible list lengths`), PASS with the change.

Fixtures: none for an empty list (`duplicate mitigated risk id` tests a different rule). cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 14. collections.cue:31, drop-rule

Changed rule: removes `if extends != _|_ { metadata: "mapping-references": [#MappingReference, ...] }` from
`#Catalog`.

What the rule stops: a catalog that extends another catalog without declaring any
`metadata.mapping-references`.

Example: `base-capcat.yaml` plus:

```yaml
extends:
  - reference-id: BASE-CATALOG
```

Quick run: FAIL on `879a71c` (`metadata."mapping-references".0.id: incomplete value string`), PASS with the
change.

Fixtures: none. No file in `test/test-data` or `examples` uses `extends` at all. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 15. policy.cue:32, drop-rule

Changed rule: removes `for j, roleId in contacts.responsible { _policyRoleValidationResp: ... }`.

What the rule stops: a policy whose `contacts.responsible` names a role that is not declared in
`stakeholders.roles`.

Example: `base-policy.yaml` with `responsible: [no-such-role]`.

Quick run: FAIL on `879a71c` (`does not satisfy list.Contains("no-such-role")`), PASS with the change.

Fixtures: `policy with unknown role id` exists, but it puts the unknown role in `accountable` only. The
responsible, consulted and informed checks (policy.cue:32, 39, 44) have no fixture. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 16. auditlog.cue:109, drop-hidden

Changed rule: `_auditOwnerValidationResp: "\(j)": _validRoleIds & list.Contains(roleId)` becomes
`(...) | _`, so it accepts anything.

What the rule stops: an audit log whose `owner.responsible` names a role that is not declared in
`stakeholders.roles`.

Example: `base-audit.yaml` with `responsible: [no-such-role]`.

Quick run: FAIL on `879a71c` (`does not satisfy list.Contains("no-such-role")`), PASS with the change.

Fixtures: `audit log with unknown role id` has the unknown role in `accountable` only, as in case 15.
cue-excludes: no.

Side note: that fixture (`bad-audit-log-unknown-role.yaml`) also leaves out `entries` under its
`criteria-reference`. With the role fixed it still fails, with
`results.0."criteria-reference".entries.0."reference-id": incomplete value string`. So it breaks two rules.
The header of `fixtures.yaml` says a few older fixtures do this. One quick run, not reproduced.

Guess: **missing test**. **Checked by the author** (case1 in "Check it yourself"): FAIL unchanged, PASS changed.
The run with the role fixed is still only the quick run.

### 17. riskcatalog.cue:57, drop-hidden

Changed rule: `_riskOwnerValidationCons: "\(i)_\(j)": _validRoleIds & list.Contains(roleId)` becomes
`(...) | _`.

What the rule stops: a risk whose `owner.consulted` names an undeclared role.

Example: gemara's `test/test-data/good-risk-catalog-stakeholders.yaml` with `consulted: [affected]` changed to
`consulted: [no-such-role]`.

Quick run: FAIL on `879a71c` (`does not satisfy list.Contains("no-such-role")`), PASS with the change.

Fixtures: `risk catalog with unknown role id on risk` again uses `accountable` only. cue-excludes: no.

Guess: **missing test**. Cases 15 to 17 suggest one pattern across policy, audit log and risk catalog: only
the accountable slot is tested. 24 of the 28 drop-rule and drop-hidden survivors in the report are role checks
on the responsible, consulted or informed slots. A 25th, policy.cue:36 (the accountable role check), survives
even though its fixture exists. My guess, not run: the unknown role also fails the "accountable role must have
an assignment" check on the next line, which gives the same `list.Contains("unknown-role")` text, so the
fixture still matches. **Checked by the author** for case 17 itself (case2 in "Check it yourself"): FAIL
unchanged, PASS changed. The policy.cue:36 guess is not checked.

### 18. auditlog.cue:128, open-enum

Changed rule: `#ResultType: "Gap" | "Finding" | "Observation" | "Strength"` becomes `#ResultType: string`.

What the rule stops: an audit result whose type is not one of the four values.

Example: `base-audit.yaml` with `type: Excellent` on the result.

Quick run: FAIL on `879a71c` (`results.0.type: conflicting values "Finding" and "Excellent"`), PASS with the
change.

Fixtures: none. cue-excludes: no.

Guess: **missing test**. **Checked by the author** (case4 in "Check it yourself"): FAIL unchanged, PASS
changed.

### 19. mappingdocument.cue:95, open-enum

Changed rule: the nine-value `#RelationshipType` (`implements`, `implemented-by`, ..., `relates-to`) becomes
`string`.

What the rule stops: a mapping with a relationship that is not one of the nine.

Example: `base-mapping.yaml` with `relationship: maps-to`.

Quick run: FAIL on `879a71c` (`mappings.0.relationship: 9 errors in empty disjunction`), PASS with the
change.

Fixtures: none. The fixtures and examples use six of the nine values, all valid. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

### 20. policy.cue:277, open-enum

Changed rule: `#RetentionKind: "minimum" | "maximum"` becomes `#RetentionKind: string`.

What the rule stops: a retention obligation whose kind is neither `minimum` nor `maximum`.

Example: `base-policy.yaml` with this added under `adherence`:

```yaml
  retention-obligations:
    - id: RET-1
      kind: floor
      implements:
        reference-id: NIST-800-53
        entry-id: AU-11
      anchor: collected-at
      duration: P1Y
```

Quick run: FAIL on `879a71c` (`kind: conflicting values "maximum" and "floor"`), PASS with the change.

Fixtures: none. Fixtures only use `minimum` and `maximum`. cue-excludes: no.

Guess: **missing test**. Not yet checked by the author.

## Appendix: base documents

Each of these passes `gemara-check examples --schema "$T\gemara-main"` on `879a71c`.

`base-lexicon.yaml`

```yaml
metadata:
  id: lex-1
  type: Lexicon
  gemara-version: "1.1.0"
  description: Tiny lexicon
  author:
    id: me
    name: Me
    type: Human
title: Tiny lexicon
terms:
  - id: sbom
    title: SBOM
    definition: Software bill of materials.
```

`base-cc.yaml`

```yaml
metadata:
  id: cc-1
  type: ControlCatalog
  gemara-version: "1.1.0"
  description: Tiny control catalog
  author:
    id: me
    name: Me
    type: Human
  applicability-groups:
    - id: prod
      title: Production
      description: Production.
title: Tiny control catalog
groups:
  - id: dp
    title: Data protection
    description: Data protection.
controls:
  - id: C-1
    group: dp
    title: Encrypt data at rest
    objective: Stored data is encrypted.
    assessment-requirements:
      - id: C-1.AR1
        text: The system MUST encrypt data at rest.
        applicability: [prod]
```

`base-policy.yaml`

```yaml
metadata:
  id: pol-1
  type: Policy
  gemara-version: "1.1.0"
  description: Tiny policy
  author:
    id: me
    name: Me
    type: Human
title: Tiny policy
stakeholders:
  parties:
    - id: sec
      name: Security team
      type: Group
  roles:
    - id: owner
      title: Owner
  assignments:
    - role-id: owner
      party-ids: [sec]
contacts:
  responsible: [owner]
  accountable: [owner]
scope:
  in:
    technologies: [Cloud Computing]
imports:
  catalogs:
    - reference-id: NIST-800-53
adherence:
  non-compliance: Systems are quarantined.
```

`base-eval.yaml`

```yaml
metadata:
  id: eval-1
  type: EvaluationLog
  gemara-version: "1.1.0"
  description: Tiny evaluation log
  author:
    id: me
    name: Me
    type: Software
result: Not Run
target:
  id: repo
  name: Repo
  type: Software
evaluations:
- name: access control
  control:
    reference-id: OSPS-B
    entry-id: OSPS-AC-01
  result: Not Run
  message: Did not run
  assessment-logs:
  - requirement:
      entry-id: OSPS-AC-01.01
    description: MFA is required.
    result: Not Run
    message: Did not run
    applicability: [Maturity Level 1]
    steps: [check.mfa]
```

`base-audit.yaml`

```yaml
metadata:
  id: audit-1
  type: AuditLog
  gemara-version: "1.1.0"
  description: Tiny audit log
  author:
    id: me
    name: Me
    type: Human
  mapping-references:
    - id: sec-policy
      title: Security policy
      version: "1.0"
target:
  id: repo
  name: Repo
  type: Software
stakeholders:
  parties:
    - id: auditor-1
      name: Auditor One
      type: Human
  roles:
    - id: auditor
      title: Lead auditor
owner:
  responsible: [auditor]
  accountable: [auditor]
summary: Tiny audit.
criteria:
  - reference-id: sec-policy
results:
  - id: R-1
    title: MFA verified
    type: Strength
    description: MFA is enforced.
    criteria-reference:
      reference-id: sec-policy
      entries:
        - reference-id: SP-1
```

`base-guidance.yaml`

```yaml
metadata:
  id: gc-1
  type: GuidanceCatalog
  gemara-version: "1.1.0"
  description: Tiny guidance catalog
  author:
    id: me
    name: Me
    type: Human
title: Tiny guidance
type: Standard
groups:
  - id: sec
    title: Security
    description: Security guidelines.
guidelines:
  - id: GL-1
    group: sec
    title: Use MFA
    objective: Accounts use MFA.
    state: Active
```

`base-mapping.yaml`

```yaml
title: Tiny mapping
metadata:
  id: map-1
  type: MappingDocument
  gemara-version: "1.1.0"
  description: Tiny mapping
  author:
    id: me
    name: Me
    type: Human
  mapping-references:
    - id: SRC
      title: Source
      version: "1.0"
    - id: TGT
      title: Target
      version: "1.0"
source-reference:
  reference-id: SRC
  entry-type: Control
target-reference:
  reference-id: TGT
  entry-type: Guideline
mappings:
  - id: m1
    source: S1
    relationship: implements
    targets:
      - entry-id: T1
```

`base-capcat.yaml`

```yaml
metadata:
  id: cap-1
  type: CapabilityCatalog
  gemara-version: "1.1.0"
  description: Tiny capability catalog
  author:
    id: me
    name: Me
    type: Human
title: Tiny capability catalog
groups:
  - id: infra
    title: Infrastructure
    description: Infrastructure.
capabilities:
  - id: CAP-1
    title: Container runtime
    description: Runs containers.
    group: infra
```

## Check it yourself

Five of the cases above, as PowerShell blocks. Each one can be pasted into the same window on its own.

| Block | Case | File:line | Kind | Guess | My run |
|---|---|---|---|---|---|
| case1 | 16 | auditlog.cue:109 | drop-hidden, role check on `responsible` | missing test | FAIL unchanged, PASS changed |
| case2 | 17 | riskcatalog.cue:57 | drop-hidden, role check on `consulted` | missing test | FAIL unchanged, PASS changed |
| case3 | 2 | controlcatalog.cue:45 | optional | missing test | FAIL unchanged, PASS changed |
| case4 | 18 | auditlog.cue:128 | open-enum | missing test | FAIL unchanged, PASS changed |
| case5 | 12 | mappingdocument.cue:49 | allow-empty | makes no difference | FAIL on both |

I ran all 5 blocks and every result matched the guess, so these 5 are **Checked by the author**: 4 missing
tests and 1 that makes no difference.

Each block does the same steps:

1. It makes `$T\triage\caseN` fresh. It deletes only that folder, if it is there from an earlier paste.
2. It copies `$T\gemara-main` twice, to `unchanged` and `changed`.
3. In `changed` it applies the one change as a plain string replace. Then it prints the changed line with
   `Select-String`. If the old text is not found, it prints `OLD TEXT NOT FOUND` and nothing is changed.
4. It writes the example to `example.yaml`.
5. It runs `cue vet -c -d '<definition>'` in each copy. `cue vet` prints nothing when a file passes, so each
   run is followed by a PASS or FAIL line from its exit code.

The files are read and written with `[IO.File]`, because `Set-Content` in Windows PowerShell 5.1 can change
the file's encoding. Each old text was checked to appear exactly once in its file on `879a71c`.

The two drop-hidden blocks write the change as `_name: ({"\(j)": ...}) | _`. That is the same as what
`coverage` does: it wraps the hidden field's whole value, `{"\(j)": ...}`, in `( ) | _`.

### case1: auditlog.cue:109, unknown role in `owner.responsible` (case 16)

```powershell
$T = "$env:TEMP\gemara-research"
$C = "$T\triage\case1"
if (Test-Path $C) { Remove-Item -Recurse -Force $C }
New-Item -ItemType Directory -Force $C | Out-Null
Copy-Item -Recurse "$T\gemara-main" "$C\unchanged"
Copy-Item -Recurse "$T\gemara-main" "$C\changed"

$file = "$C\changed\auditlog.cue"
$old  = '_auditOwnerValidationResp: "\(j)": _validRoleIds & list.Contains(roleId)'
$new  = '_auditOwnerValidationResp: ({"\(j)": _validRoleIds & list.Contains(roleId)}) | _'
$text = [IO.File]::ReadAllText($file)
if (-not $text.Contains($old)) { "OLD TEXT NOT FOUND" }
[IO.File]::WriteAllText($file, $text.Replace($old, $new))
Select-String -Path $file -SimpleMatch -Pattern $new

[IO.File]::WriteAllText("$C\example.yaml", @'
metadata:
  id: audit-1
  type: AuditLog
  gemara-version: "1.1.0"
  description: Tiny audit log
  author:
    id: me
    name: Me
    type: Human
  mapping-references:
    - id: sec-policy
      title: Security policy
      version: "1.0"
target:
  id: repo
  name: Repo
  type: Software
stakeholders:
  parties:
    - id: auditor-1
      name: Auditor One
      type: Human
  roles:
    - id: auditor
      title: Lead auditor
owner:
  responsible: [no-such-role]
  accountable: [auditor]
summary: Tiny audit.
criteria:
  - reference-id: sec-policy
results:
  - id: R-1
    title: MFA verified
    type: Strength
    description: MFA is enforced.
    criteria-reference:
      reference-id: sec-policy
      entries:
        - reference-id: SP-1
'@)

Push-Location "$C\unchanged"
"--- unchanged (expect FAIL) ---"
cue vet -c -d '#AuditLog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location

Push-Location "$C\changed"
"--- changed (expect PASS) ---"
cue vet -c -d '#AuditLog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location
```

In the quick run, the unchanged copy printed an error containing `does not satisfy list.Contains("no-such-role")`.

My run: FAIL unchanged, PASS changed. Checked by the author.

### case2: riskcatalog.cue:57, unknown role in a risk's `owner.consulted` (case 17)

The example is gemara's `test/test-data/good-risk-catalog-stakeholders.yaml` with `consulted: [affected]`
changed to `[no-such-role]`.

```powershell
$T = "$env:TEMP\gemara-research"
$C = "$T\triage\case2"
if (Test-Path $C) { Remove-Item -Recurse -Force $C }
New-Item -ItemType Directory -Force $C | Out-Null
Copy-Item -Recurse "$T\gemara-main" "$C\unchanged"
Copy-Item -Recurse "$T\gemara-main" "$C\changed"

$file = "$C\changed\riskcatalog.cue"
$old  = '_riskOwnerValidationCons: "\(i)_\(j)": _validRoleIds & list.Contains(roleId)'
$new  = '_riskOwnerValidationCons: ({"\(i)_\(j)": _validRoleIds & list.Contains(roleId)}) | _'
$text = [IO.File]::ReadAllText($file)
if (-not $text.Contains($old)) { "OLD TEXT NOT FOUND" }
[IO.File]::WriteAllText($file, $text.Replace($old, $new))
Select-String -Path $file -SimpleMatch -Pattern $new

[IO.File]::WriteAllText("$C\example.yaml", @'
metadata:
  id: ISO-42001-AI-RISK-CATALOG
  type: RiskCatalog
  gemara-version: "1.1.0"
  version: "1.0.0"
  description: Example AI Risk Catalog showcasing ISO 42001 Stakeholder and Role Assignments
  author:
    id: ai-governance-team
    name: AI Governance Team
    type: Human

title: AI Governance Risk Catalog (ISO 42001)

groups:
  - id: CAT-AI-ETHICS
    title: AI Ethics and Fairness
    description: Risks related to bias, discrimination, and model unfairness
    appetite: Minimal

stakeholders:
  parties:
    - id: ai-governance-office
      name: AI Governance Office
      type: Group
      contact:
        name: Chief AI Ethics Officer
        email: ethics@example.org
    - id: portfolio-managers
      name: Portfolio Managers
      type: Group
    - id: regulator-fca
      name: Financial Conduct Authority
      type: Group
      uri: https://www.fca.org.uk
  roles:
    - id: accountable
      title: Accountable
      description: Ultimately answerable for correct risk oversight
    - id: responsible
      title: Responsible
      description: Operational team executing mitigations
    - id: affected
      title: Affected
      description: Interested party impacted by model behavior or decisions
    - id: regulator
      title: Regulator
      description: Supervisory body exercising regulatory oversight
  assignments:
    - role-id: accountable
      party-ids: [ai-governance-office]
    - role-id: responsible
      party-ids: [ai-governance-office]
    - role-id: affected
      party-ids: [portfolio-managers]
    - role-id: regulator
      party-ids: [regulator-fca]

risks:
  - id: RISK-MODEL-BIAS
    title: Unintended Algorithmic Bias in Portfolio Decisions
    description: Model predictions systematically disfavor certain demographic segments.
    group: CAT-AI-ETHICS
    severity: High
    owner:
      responsible:
        - responsible
      accountable:
        - accountable
      consulted:
        - no-such-role
      informed:
        - regulator
    impact: Regulatory penalties, reputational damage, and unfair customer outcomes.
'@)

Push-Location "$C\unchanged"
"--- unchanged (expect FAIL) ---"
cue vet -c -d '#RiskCatalog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location

Push-Location "$C\changed"
"--- changed (expect PASS) ---"
cue vet -c -d '#RiskCatalog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location
```

In the quick run, the unchanged copy printed an error containing `does not satisfy list.Contains("no-such-role")`.

My run: FAIL unchanged, PASS changed. Checked by the author.

### case3: controlcatalog.cue:45, control with no title (case 2, optional)

```powershell
$T = "$env:TEMP\gemara-research"
$C = "$T\triage\case3"
if (Test-Path $C) { Remove-Item -Recurse -Force $C }
New-Item -ItemType Directory -Force $C | Out-Null
Copy-Item -Recurse "$T\gemara-main" "$C\unchanged"
Copy-Item -Recurse "$T\gemara-main" "$C\changed"

$file = "$C\changed\controlcatalog.cue"
$old  = 'title: string'
$new  = 'title?: string'
$text = [IO.File]::ReadAllText($file)
if (-not $text.Contains($old)) { "OLD TEXT NOT FOUND" }
[IO.File]::WriteAllText($file, $text.Replace($old, $new))
Select-String -Path $file -SimpleMatch -Pattern $new

[IO.File]::WriteAllText("$C\example.yaml", @'
metadata:
  id: cc-1
  type: ControlCatalog
  gemara-version: "1.1.0"
  description: Tiny control catalog
  author:
    id: me
    name: Me
    type: Human
  applicability-groups:
    - id: prod
      title: Production
      description: Production.
title: Tiny control catalog
groups:
  - id: dp
    title: Data protection
    description: Data protection.
controls:
  - id: C-1
    group: dp
    objective: Stored data is encrypted.
    assessment-requirements:
      - id: C-1.AR1
        text: The system MUST encrypt data at rest.
        applicability: [prod]
'@)

Push-Location "$C\unchanged"
"--- unchanged (expect FAIL) ---"
cue vet -c -d '#ControlCatalog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location

Push-Location "$C\changed"
"--- changed (expect PASS) ---"
cue vet -c -d '#ControlCatalog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location
```

In the quick run, the unchanged copy printed `controls.0.title: incomplete value string`.

My run: FAIL unchanged, PASS changed. Checked by the author.

### case4: auditlog.cue:128, audit result with an unknown type (case 18, open-enum)

```powershell
$T = "$env:TEMP\gemara-research"
$C = "$T\triage\case4"
if (Test-Path $C) { Remove-Item -Recurse -Force $C }
New-Item -ItemType Directory -Force $C | Out-Null
Copy-Item -Recurse "$T\gemara-main" "$C\unchanged"
Copy-Item -Recurse "$T\gemara-main" "$C\changed"

$file = "$C\changed\auditlog.cue"
$old  = '#ResultType: "Gap" | "Finding" | "Observation" | "Strength"'
$new  = '#ResultType: string'
$text = [IO.File]::ReadAllText($file)
if (-not $text.Contains($old)) { "OLD TEXT NOT FOUND" }
[IO.File]::WriteAllText($file, $text.Replace($old, $new))
Select-String -Path $file -SimpleMatch -Pattern $new

[IO.File]::WriteAllText("$C\example.yaml", @'
metadata:
  id: audit-1
  type: AuditLog
  gemara-version: "1.1.0"
  description: Tiny audit log
  author:
    id: me
    name: Me
    type: Human
  mapping-references:
    - id: sec-policy
      title: Security policy
      version: "1.0"
target:
  id: repo
  name: Repo
  type: Software
stakeholders:
  parties:
    - id: auditor-1
      name: Auditor One
      type: Human
  roles:
    - id: auditor
      title: Lead auditor
owner:
  responsible: [auditor]
  accountable: [auditor]
summary: Tiny audit.
criteria:
  - reference-id: sec-policy
results:
  - id: R-1
    title: MFA verified
    type: Excellent
    description: MFA is enforced.
    criteria-reference:
      reference-id: sec-policy
      entries:
        - reference-id: SP-1
'@)

Push-Location "$C\unchanged"
"--- unchanged (expect FAIL) ---"
cue vet -c -d '#AuditLog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location

Push-Location "$C\changed"
"--- changed (expect PASS) ---"
cue vet -c -d '#AuditLog' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location
```

In the quick run, the unchanged copy printed `results.0.type: conflicting values "Finding" and "Excellent"`.

My run: FAIL unchanged, PASS changed. Checked by the author.

### case5: mappingdocument.cue:49, empty targets list (case 12, makes no difference)

Here both runs should fail. Line 83 (`targets?: [#MappingTarget, ...#MappingTarget]`) still forbids an empty
list. If the changed copy passes, the guess for case 12 is wrong.

```powershell
$T = "$env:TEMP\gemara-research"
$C = "$T\triage\case5"
if (Test-Path $C) { Remove-Item -Recurse -Force $C }
New-Item -ItemType Directory -Force $C | Out-Null
Copy-Item -Recurse "$T\gemara-main" "$C\unchanged"
Copy-Item -Recurse "$T\gemara-main" "$C\changed"

$file = "$C\changed\mappingdocument.cue"
$old  = 'targets: [#MappingTarget, ...#MappingTarget]'
$new  = 'targets: [...#MappingTarget]'
$text = [IO.File]::ReadAllText($file)
if (-not $text.Contains($old)) { "OLD TEXT NOT FOUND" }
[IO.File]::WriteAllText($file, $text.Replace($old, $new))
Select-String -Path $file -SimpleMatch -Pattern $new

[IO.File]::WriteAllText("$C\example.yaml", @'
title: Tiny mapping
metadata:
  id: map-1
  type: MappingDocument
  gemara-version: "1.1.0"
  description: Tiny mapping
  author:
    id: me
    name: Me
    type: Human
  mapping-references:
    - id: SRC
      title: Source
      version: "1.0"
    - id: TGT
      title: Target
      version: "1.0"
source-reference:
  reference-id: SRC
  entry-type: Control
target-reference:
  reference-id: TGT
  entry-type: Guideline
mappings:
  - id: m1
    source: S1
    relationship: implements
    targets: []
'@)

Push-Location "$C\unchanged"
"--- unchanged (expect FAIL) ---"
cue vet -c -d '#MappingDocument' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location

Push-Location "$C\changed"
"--- changed (expect FAIL too) ---"
cue vet -c -d '#MappingDocument' . "$C\example.yaml"
if ($LASTEXITCODE -eq 0) { "PASS" } else { "FAIL" }
Pop-Location
```

In the quick run, both copies printed `mappings.0.targets: incompatible list lengths`.

My run: FAIL on both. Checked by the author. The rule is repeated at mappingdocument.cue lines 49 and
83, so the change makes no difference.
