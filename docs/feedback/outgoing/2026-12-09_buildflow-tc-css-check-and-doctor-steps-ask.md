# Upstream ask: BuildFlow: `tc-css-check` and `tc-doctor` steps for Go modules that require templ-components

**Status:** DRAFT, not filed. Hand to the owner, who files it. 2026-12-09.

Target: LarsArtmann/BuildFlow, `master` read at `f00affb7a` and re-checked at `03ea3676c`. Plan of record:
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md`, task T16. The ledger answers owner question Q2:
the two asks are written and handed over, never filed
(`~/.cache/go-appkit/ui-onramp-2026-12-09/exec/execution-log.md`, lines 10-12).

## Title

New detect-only steps `tc-css-check` and `tc-doctor` for Go modules whose go.mod requires templ-components

## Issue body

````markdown
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; it rides a general go-ahead for a
> task list that named it, so the text itself is unread.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## What breaks

templ-components hands its stylesheet to the consumer's Tailwind build, and every mistake in that hand-off is
silent: the page renders unstyled and nothing fails. Its verifier `tc css check` is read-only and exits 1 on
a finding (ADR-0050, `docs/adr/0050-css-delivery-sync-and-verification.md` lines 24 and 170-174).

- **Fleet run, 2026-11-25:** 47 consumer repositories, none passing (ADR-0050 lines 82-87). 33 import no
  library stylesheet, 14 have no Tailwind entry file, 3 name a vendor tree that does not exist where CSS is
  compiled, 1 lists single library files by hand, and only 5 scan the vendor tree as a directory.
- **Nine mechanisms for one job** (lines 30-42): `@source` into `vendor/`, a class corpus copied under three
  file names, a sibling checkout path, a copied source tree, 14 hand-curated `@source` lines, a generated file
  with absolute module-cache paths, an absolute path to a stale version, a script-generated entry, nothing.
- **Run of 2026-12-09** (`~/.cache/go-appkit/ui-onramp-2026-12-09/exec/t08-css-legs.log`): a scratch module
  requiring `templ-components v1.28.0` and `go-appkit/appshell v0.1.0`, Tailwind 4.3.3, canary `.min-h-48` from
  appshell's templates. `tc css check` passed; the compiles lost that class and none failed:

| Layout                                      | Without appshell's `@source` line | With the line            |
| ------------------------------------------- | --------------------------------- | ------------------------ |
| Synced, `tc css sync` (log lines 37-52)     | 125894 B, canary absent           | 126630 B, canary present |
| Vendored, `go mod vendor` (log lines 70-82) | 104524 B, canary absent           | 105226 B, canary present |

The same log shows the limit of the check: it verifies templ-components' own delivery and passed on the synced
entry that lacked appshell's line (log line 36), so the steps proposed below do not cover a second library.

## Source-level cause

At `f00affb7a`, `tailwind-build` compiles what an entry names and adds nothing (dedented, comments mine):

```go
// skip-validate
// tools/providers/tailwind_tools.go, lines 127 and 129
args := []string{"--input", ep.input, "--output", ep.output}
output, err := runner.Run(ctx, "tailwindcss", args...)
// tools/providers/registration_2.go, lines 87-88
desc(NewTailwindBuildProvider(runner), "Builds CSS with tailwindcss v4 CLI"),
"pnpm add -D tailwindcss @tailwindcss/cli",
```

The file has no write primitive; no entry means `return report, nil` (lines 88-93). ADR-0050 lines 99-103
name this provider: it "writes neither the library files nor the `@source` lines". No BuildFlow step runs the
verifier; `check_scripts` could, with a script file and a config entry per repository
(`model/config_substructs.go:236-246`, `tools/providers/check_script.go:30-35`).

## Proposal

Two detect-only steps (a `Detector`, no `Repairer`), each running the `tc` that `go.mod` pins, for a Go module
whose `go.mod` requires `github.com/larsartmann/templ-components`, direct or indirect, read first as
`templModuleUsesGoTool` does (`tools/providers/templ_generate_1.go:55-61`). Shared rules:

- **Exit codes, the tool's own** (`cmd/tc/css.go:152-155`, `cmd/tc/doctor.go:46-49`): 0 is clean, 1 is
  findings, one error finding carrying the tool's output. Where `cmd/tc` is not resolvable the step is
  SKIPPED with its reason in the summary, the `deferred: <reason>` no-op verdict of `tailwindPinnedOwnerDefer`
  (`tools/providers/tailwind_tools.go:95-109`), never green.
- **Opt-out:** `skip_steps` in `.buildflow.yml` (alias `disable`), a whole-tool skip
  (`docs/configuration.md:20-21`, `model/config_substructs.go:21`, `config/materialize.go:111-114`):

  ```yaml
  skip_steps:
    - tc-css-check
    - tc-doctor
  ```

- **Placement:** `tools/providers/`, one `buildProviderList` line and a `ToolXxx` constant
  (`AGENTS.md:73`, `:160`), or a toolsdk self-registering provider (`AGENTS.md:76`).

The steps:

- [ ] **`tc-css-check`** runs `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check`
      (`docs/cli.md:204` in templ-components).
- [ ] **`tc-doctor`** runs `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc doctor`
      (the form of `docs/cli.md:13` with the command of `docs/cli.md:99`).

## Scope

- **Benefits:** every Go module that requires the library (110 `go.mod` files in 80 repositories at the
  2026-11-17 audit, ADR-0050 line 28). Nothing is installed; `go run` builds `tc` at the pinned version.
- **Unaffected:** projects that do not require the library see no step. Neither `tc` command writes in the
  tree (`cmd/tc/css.go:246` sits in `cssSync`; `tc doctor` execs only `git config`, `cmd/tc/doctor.go:656`).
- **Your call, severity:** `AGENTS.md:162` keeps findings no repairer fixes below the error gate. A detect-only
  gate is either the `#156` exception class or a warning that consumers elevate through `error_rules`.
- **Your call, indirect-only modules:** the check fails with `Tailwind entry found` where no entry exists
  (`cmd/tc/css.go:357-359`, `725-730`), and ADR-0050 counts that case as a finding (lines 83-84).
````

## Verification against the gates

Run on 2026-12-09, read-only. Paths without a repository name are under `/home/lars/projects/BuildFlow`,
read at `f00affb7a` and re-checked at `03ea3676c`. The five gates of `verify-before-filing` were applied
claim by claim; each paragraph records what was read.

**Gate 1, does `tailwind-build` leave the hand-off undone today.** Yes. In
`tools/providers/tailwind_tools.go` the only spawn in the file is line 127
`args := []string{"--input", ep.input, "--output", ep.output}` and line 129
`output, err := runner.Run(ctx, "tailwindcss", args...)`; an entry is a CSS file containing
`@import "tailwindcss"` (line 17); the declared outputs are `**/styles.css` and `**/*.out.css` (line 60). The
file holds no write primitive (`rg -n 'WriteFile|atomicwrite|os\.Create|os\.Rename|os\.Remove'` on it: no
hit), and lines 88-93 return `report, nil` when no entry exists. The step is registered in `buildProviderList`
(`tools/providers/registration_2.go:10-16`), which `CreateAllProviders` calls at
`tools/providers/registration.go:63`, under `ToolTailwindBuild` (`domain/config/tool_name.go:173`). It compiles
what an entry already names and is silent without one.

**Gate 2, is the check already a default.** No. rg over the whole checkout (hidden and ignored files included;
`.git`, `tmp` and `.ruff_cache` excluded; the same flags find `tailwind-build` in 23 files, so the search
works): `tc css`, `css check` (case-insensitive), `tc doctor`, `tc-css-check`, `tc-doctor` and `ADR-0050` have
no hit. `templ-components` has 11 hits in Go source, all comments or a test fixture that name the repository
as an earlier incident or fixture class (`tools/providers/license_defer.go:41`,
`domain/file/ignore_dirs.go:116`, `tools/gomod/tidy.go:24` and eight more); the rest sit in `docs/status`,
`docs/planning` and `CHANGELOG.md`. `TODO_LIST.md` has no row (its two `tailwind` hits are PR3 and DS26). The
nearest mechanisms are `check_scripts`, an executable script plus one `.buildflow.yml` entry per repository
(`model/config_substructs.go:236-246`), and `go-tool-run`, which runs each declared tool with `--help`
(`tools/providers/compliance_tools.go:199`).

**Gate 3, who is affected and how the step knows.** A Go module whose `go.mod` carries a require line for
`github.com/larsartmann/templ-components`. Verified: go-appkit `appshell/go.mod:8` (`v1.28.0`, direct) and
`preset/go.mod:58`, `docs/go.mod:26`, `health/go.mod:41`, `integration/go.mod:119` (`// indirect`), plus the
scratch module of the run (log line 5). `tc` reads the same line and strips line comments first
(`cmd/tc/css.go:1174-1197`, `1275-1290` in templ-components). BuildFlow's static trigger sees files, languages,
binaries and the root directory only (`ProjectState`, `domain/tool/tool_provider.go:135-149`), so the detection
is a per-module `go.mod` read inside the provider, which `templModuleUsesGoTool` already does
(`tools/providers/templ_generate_1.go:55-61`).

**Gate 4, would the steps fix the problem.** For templ-components' own hand-off, yes; for a second library, no.
The 2026-12-09 log proves the silent half: the `tailwindcss --input --output` compile succeeds with a library's
classes missing in both layouts (synced 125894 B without appshell's line and 126630 B with it, lines 37-52;
vendored 104524 B without and 105226 B with, lines 70-82; canary `.min-h-48` absent or present to match), and
`tc css check` exits 0 on a compliant entry in both layouts (lines 23-36 and 60-69), so the step is green where
the hand-off is done. The log does not prove the catching half for that gap: the check passed on the synced
entry whose compile lacked the canary (line 36 comes before line 42), and in the vendored leg it ran only on the
entry that still had appshell's line (`t08-css-legs.sh:104` against `:115-116`). The catching half rests on
ADR-0050's fleet run (47 of 47) and on source: no entry is a failing check (`cmd/tc/css.go:357-359`, `725-730`).

**Gate 5, does it already exist.** No. On LarsArtmann/BuildFlow, `gh search issues` with `--state open` and
`--state closed`: `tc css`, `css check`, `tc doctor`, `stylesheet` and `tailwind` return nothing in either
state; `templ-components` returns nothing open and three closed (#118 FileContract cycle, #37 single-step `-s`
error, #32 go.mod corruption), none about stylesheets. `gh search prs`: `tc css`, `css check`,
`templ-components` and `tc doctor` are empty in both states; `tailwind` is empty open and returns #44 closed
(merged 2026-10-13, tailwind-build excludes and minify). The list form agrees:
`gh issue list --state all --search tailwind` is empty and `--search css` gives #80 and #121, both closed
(prettier-format, treefmt ownership). Open PRs: #116, a Dependabot bump. templ-components has no issue for
`BuildFlow` or `tc css check` in either state; it tracks the wiring as TODO row 517 (`TODO_LIST.md:27`).
Titles are in the notes below.

## Manager notes

Verified 2026-12-09, read-only. No build, test or `go run` was executed for this file.

- **Freshness.** BuildFlow `master` was read at `f00affb7a` (2026-12-09) and re-printed at `03ea3676c`
  after four daemon commits: `git diff --name-only f00affb7a..03ea3676c` lists four files, none cited here,
  the quoted lines print the same, and the gate 2 searches still return no hit. The cited files are clean in
  `git status`; `tailwind_tools.go` last changed in `f3020ecd9` (2026-11-14), `registration_2.go` in
  `f43c25f68` (2026-11-25).
- **templ-components.** The checkout is at `df7d5b71` on branch `integrate/open-work`. `cmd/tc/css.go` is
  identical to the v1.28.0 copy under `/mnt/buildcache/go-mod` (`diff` empty). `cmd/tc/doctor.go` differs in one
  line: `templGeneratedWith` is `v0.3.1100` at v1.28.0 and `v0.3.1118` in the checkout (line 363). ADR-0050,
  `docs/cli.md` and `TODO_LIST.md` last changed in `b43dbbb3` (2026-12-01) and are clean.
- **Gate 5 titles.** Closed issues matching `templ-components`: #118 (nix-fmt's tree-wide FileContract
  cycles with govalid-generate), #37 (Single-step -s runs error with "no tools matched the project state"),
  #32 (buildflow update corrupts multi-module workspace go.mods). Closed PR matching `tailwind`: #44
  (tailwind-build: respect excludes and drop the --minify default). Closed issues matching `css`: #80
  (prettier-format reports success over a file prettier --check rejects), #121 (treefmt ownership: a
  `settings.formatter.<name>` block without `programs.<name>.enable` is always). The one open PR is #116
  (chore(deps): bump the actions group across 1 directory with 3 updates). Parentheses hold title substrings.
- **Not in the body.** BuildFlow's own `go.mod` files carry no require line for the library (rg over `go.mod`
  files: no hit). The exit-to-finding mapping proposed there is the one `checkScriptDetector` applies
  (`tools/providers/check_script.go:82-87`). The steps execute `go`, as `templ-generate` does
  (`tools/providers/additional_tools.go:146`), and need no `tailwindcss` binary: neither command execs it
  (`cmd/tc/css.go` has no exec call; `cmd/tc/doctor.go:656` execs `git` only). The run used v1.28.0 from the
  local module cache; the proxy was not queried, so the precondition of TODO row 517 ("Needs a release that
  carries `tc css` on the module proxy first") is shown for this machine only. `tc doctor` was not run in this
  session; it is read from `docs/cli.md:80-104`, `cmd/tc/doctor.go:17-52` and `cmd/tc/main.go:260`. The canary
  (`.min-h-48`, `appshell/views.templ:30`, absent from templ-components v1.28.0) is
  `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/t08-evidence.md:15-16`.
- **Two counts differ.** ADR-0050 lines 82-83 say 47 consumer repositories, none passing; TODO row 517 says
  "47 of 48 consumer repos". The body uses the ADR.
- **Seventy scripts.** The plan says "The fleet lever is one ask, not seventy scripts"
  (`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md:91`, F27) and "Seventy per-project scripts" (`:137`,
  D5). The census it cites counted about 75 project directories that render HTML (`:80`, F16), not scripts. The
  body therefore carries no such number.
- **Where a provider may live.** In BuildFlow: one file in `tools/providers/` and one line in
  `CreateAllProviders` (`AGENTS.md:73`), today `buildProviderList` plus a `ToolXxx` constant (`AGENTS.md:160`).
  Outside it: a toolsdk self-registering provider with a blank import in
  `tools/providers/sdk_imports.go`; the tool must be a direct `require` in BuildFlow's `go.mod` (`AGENTS.md:76`,
  `tools/providers/sdk_imports.go:7-9`).
- **Open, not verified.** `tc css check` was not run in a module that carries the library only as an indirect
  requirement; the indirect-only bullet is read from source. Whether `go run -mod=mod` would touch `go.mod` or
  `go.sum` where a module lacks the requirement or its sums was not tested (no `go run` allowed); the body asks
  for the `go.mod` read before anything runs for that reason.
- **Wrapping.** The issue body is wrapped near 110 characters as the rules require. The two sibling asks keep
  each paragraph of the body on one line (`2026-12-06_pma-build-gate-read-only-go-cache-ask.md:15`,
  `2026-12-05_templ-components-datastar-self-host-ask.md:18`); join the lines of a paragraph before pasting if
  that is the wanted shape.
