# Decisions

Choices I made where the plan was not specific, and why.

## Milestone 1: examples

- **Flags work before or after the folder.** Go's `flag` package stops at the first argument that is not a
  flag, so `examples <folder> --schema <path>` needs the arguments to be parsed twice.
- **Subfolders are checked.** The examples in the gemara repo are in subfolders.
- **A file without a known `metadata.type` fails.** Skipping it could hide a broken example.
- **An empty folder is an error (exit code 2).** Otherwise a mistyped path would look like success.
- **One status line per file, with all its errors indented below.** A short error on the same line would hide
  the line numbers.
- **`yaml.Validate` is used as it is, even though it can stop before listing every error.** Pass or fail is
  still right. In `issue-28/adherence.yaml` it shows the executor error but not `Remediate`, so I added
  `adherence-enforcement.yaml`, which has only that problem.
- **The repeated key in `issue-28/risks.yaml` is reported by `DetectType`, before the schema is used.**
  A separate test checks that `#Policy` rejects the file too.
- **The #28 documents use valid contacts.** #28 says the contacts template is also wrong, but leaves it out.
  With valid contacts, each file fails only because of the template it is for.
- **`go.mod` says `go 1.26.0`.** That is the lowest version go-gemara allows. I build with 1.27.5.

## Milestone 2: coverage

- **Surviving changes do not give exit code 1.** Some of them make no difference, so they are not failures.
- **The run stops if a fixture is wrong before any change.** My old program only printed a warning, but then
  every change would count as killed.
- **Invalid changes are listed in the report.** My old program counted them separately too. Listing them shows
  which rules the run could not test.
- **`cue-excludes` is ignored, like in my old program.** Using it could change the known result.
- **Every invalid fixture needs a `cue-error`.** Without one, any error would count, so the fixture could hide a
  change. Gemara's own test has the same rule.
- **Comments are removed before looking for rules.** My old program kept them, so 137 of the 362 rules in the
  gemara report started with a comment. The results did not change.
- **No new kinds of change were added.** The README lists what is not tried. New kinds would change the 534.
- **The sample repo is tiny and not a Gemara schema,** so the expected result can be worked out by hand.

## Milestone 4: research

- **`gemara-publish-action` was not on my machine.** I read a temporary copy of the public repo.
- **The website was not on my machine either.** I used a temporary copy of the public repo.
- **Only whole documents were copied out of the guides:** blocks with `metadata.type` and content after the
  metadata. The other blocks are parts of a document, so failing would mean nothing.
- **Skill templates were not filled in, except the three from #28.** They contain placeholders, and my choice
  of values could decide the result.

## Milestone 5: bench

- **One document shape:** one evaluation, N assessments, two evidence items each, all with different ids. One
  shape keeps the table small. Other shapes may give other times.
- **Only validation is timed.** Building the schema happens once per version and is left out.
- **One small validation runs before timing starts,** because CUE does some work only on first use.
- **Five runs per size, showing fastest, middle and slowest.** An average would hide one slow run.
