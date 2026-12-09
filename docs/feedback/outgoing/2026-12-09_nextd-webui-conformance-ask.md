# Conformance ask: the nextd web UI against the three appshell README chapters

**Status:** DRAFT, not filed. Hand to the owner or to nextd's next session: landing it there is theirs.
Drafted 2026-12-09 for the module `github.com/LarsArtmann/nextd` (nextd `go.mod:1`), task T22 of
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md`. nextd was read on 2026-12-09 (last check 14:10 CET)
while another session edits it, so every nextd quote is from the working tree at that time; every quoted
nextd file equalled HEAD `59243ed` (`git status --short` listed only `ui/actions_test.go`, the deleted
`ui/zz_dbg_test.go` and the untracked status document). Nothing was run there (no generator, no `tc`, no
Tailwind) and nothing was changed. `README` line numbers are those of go-appkit `appshell/README.md` as
committed at 14:03 CET (`af7aa0bcb`).

## Issue body

````markdown
> [!NOTE]
> This ask was drafted by GLM-5.4 via Crush from an AI-run investigation; it rides a general go-ahead for a
> task list that named it, so the text itself is unread.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## What differs from the blessed path

Paths without a repository are nextd's, read on 2026-12-09. The skill is go-appkit
`.agents/skills/appshell/`. nextd pins appshell v0.1.0 (`go.mod:10`).

| Row | What nextd does today | What appshell now documents | Why it matters |
| --- | --- | --- | --- |
| The stylesheet layout and its gate | A third layout, neither of the two blessed ones. The template `ui/app.css.in:28,31,34` holds `@source "__TC__";`, `@source "__APPSHELL__";` and `@import "__TC__/layout/styles/templ-components.css";`. `scripts/ui-css.sh:36` resolves the library with `go list -m -f '{{.Dir}}'` and `:43` renders the entry with `sed`, so `ui/app.css:28` reads `@source "/mnt/buildcache/go-mod/github.com/larsartmann/templ-components@v1.28.0";` and `:31` the same for `appshell@v0.1.0`. `ui/app.css` is tracked at `59243ed` with those lines although `.gitignore:65` lists it. None of `scripts/verify.sh:16-55`, `scripts/gates.sh:17-35` and the two CI workflows (`.forgejo/workflows/ci.yml:31-127`, `.github/workflows/ci.yml`) runs `tc css check`, that script or a class grep. The artifact is right on 2026-12-09: `grep -o -F '.min-h-48' ui/static/app.css` prints `.min-h-48` (145,423 bytes). | `README:259-279`: after `go mod vendor`, one entry with `@source "../vendor/github.com/larsartmann/templ-components"`, the import of its `layout/styles/templ-components.css` and `@source "../vendor/github.com/larsartmann/go-appkit/appshell"`. `README:281-309`: the synced fallback, and "Use the vendored layout until then". `README:317-319`: never an `@source` into the Go module cache. `README:327-349`: `tc css check` in the verify gate, the standalone `tailwindcss` binary, the `.min-h-48` grep. Skill `references/css-delivery.md:49-63`. | ADR-0050 (`templ-components/docs/adr/0050-css-delivery-sync-and-verification.md:24`): "Every mistake in that hand-off is silent: a page renders unstyled and nothing fails." `README:317-319`: a module-cache path "carries one machine and one version and goes stale without a sign". `tc css check` fails a vendor tree that carries another version than `go.mod` pins (ADR `:170-174`) and gives a directory outside a vendor tree no version check (templ-components v1.28.0 `cmd/tc/css.go:455-459`). In nextd an exported `TW_SOURCES` replaces the `go.mod` lookup (`scripts/ui-css.sh:35-37`) and nothing compares it with the pin. |
| The guards | Conformed on chain, hooks and tests. `ui/ui.go:58`: `return MutationGuard(cqrshtmx.RecommendedSecurityMiddleware()(mux)), nil` (one mux, one chain). `ui/ui.go:71`: `Nonce: httputil.NonceFromRequest,`. `ui/ui.go:72-79` returns the `CSRFHeaders` JSON alone. `ui/guard.go:49`: `return httputil.CSRFMiddleware(cfg)(next)`. Nonce test: `ui/ui_test.go:216-255`. Refused-POST test: `ui/guard_test.go:89-96` (403, handler not reached). Open: `ui/actions.go:75-77` says of the POST routes "The caller owns the CSRF guard", and `mountActions` is called only from `ui/actions_test.go`, so `ui.Mount` (`ui/ui.go:41-59`) serves no mutating route yet. `ui_addr.go:30-32` lets `--ui-allow-public` bind off loopback while `ui/guard.go:36-38` sets `Secure: false` for "plain http on loopback". | `README:564-570` (hosts outside appkit): the cqrs-htmx chain, `httputil.NonceFromRequest`, `httputil.CSRFMiddleware` with an `httputil.CSRFConfig`. `README:518-525`: one mux and one chain; a mutating route never passes `Mount`; `Wrap` wraps page routes only. `README:527-562`: `TestMutationNeedsCSRFToken`. Skill `references/guards.md:76-77`: "a LAN or mobile UI changes the guard posture and waits for an owner gate." | `README:521-523`: "nothing the shell does guards a mutation: you wrap it yourself." Skill `SKILL.md:65`: "A mutating route registered outside the CSRF wrapper: the refused-POST test." `references/guards.md:33-34`: a page from a second chain "carries a nonce the response header does not name, so its inline scripts do not run". |
| The templ generator discipline | Pin and output are conformed: `go.mod:7` `github.com/a-h/templ v0.3.1100` with `go.mod:130` `tool github.com/a-h/templ/cmd/templ`, the version appshell selects (go-appkit `appshell/go.mod:6`); the four `ui/pages_*_templ.go` are tracked and each says `// templ: version: v0.3.1100` at line 3. The drift leg is missing: no templ step in `scripts/verify.sh:16-55`, `scripts/gates.sh:17-35` or either CI workflow, while `STACK.md:36` states "committed `_templ.go` with a drift gate in verify.sh". Whether the committed files are what the pinned generator writes was not checked (no generator run). | Skill `references/templ-toolchain.md:10-16` (rule 1, the `tool` directive) and `:33-45` (rule 4, the drift leg), shaped like go-appkit `scripts/check-templ-fresh.sh:17-28`: a scratch copy, `fmt -fail` first, "The working tree is never written" (`:27`). `SKILL.md:48` and `:77` make the leg never optional. | `references/templ-toolchain.md:85-88`: daemon commit `e88e9e375` reformatted a template without regenerating its file and "nothing local noticed until CI went red". `SKILL.md:66`: "Stale generated files after a templ bump: the templ drift leg." `templ-toolchain.md:60-62`: one library bump moves the generator under every consumer. The leg nextd's plan names regenerates in place first (`docs/planning/2026-12-08_22-16_nextd-webui-appshell-cqrshtmx-plan.html:1100`: "generate, then `git diff --exit-code ui/`"), under the daemon that committed its generated `ui/app.css`. |

## Evidence

**Gate 1, nextd's source was read.** The decisive lines are quoted in the table: `ui/app.css:28` (the
module-cache `@source`), `scripts/ui-css.sh:43` (the `sed` that writes it), `scripts/verify.sh:16-55` (PSI,
dprint, test, race, vet, gofmt, docs-gates; no CSS, templ or `tc` leg), `ui/ui.go:58` and `:71`, `ui/guard.go:49`.
Serving the file conforms already: `ui/ui.go:55` registers `GET /app.css` and `:81` sets `props.CSSPath = cssPath`,
as `README:428-430` says. nextd's own list carries the open items (`docs/status/2026-12-09_12-27_webui-phase-0-landed-phase-1-mid-flight.md:47`,
`:49`, `:85-86`, `:119`), and its plan row T02 (`docs/planning/2026-12-08_22-16_nextd-webui-appshell-cqrshtmx-plan.html:1029`)
meant an `@source` for "vendored templ-components", done when "`tc css check` passes".

**Gate 2, the blessed path exists.** The three chapters are in go-appkit `appshell/README.md`: Stylesheets
`:239-349`, Runtime and assets `:351-430`, Nonce, CSP and CSRF `:432-570`; the skill routes to them
(`.agents/skills/appshell/SKILL.md:48-53`). They are committed and not published: only `appshell/v0.1.0` is
tagged (`git tag --list`), and the README of that tag has none of the three headings
(`git show appshell/v0.1.0:appshell/README.md`). The README names v0.1.1 as the version that brings the
class inventory (`README:277`, `:303`).

**Gate 5, nothing asks this already: not searched.** Searching and filing are the owner's act. To run before
landing: `gh search issues --repo LarsArtmann/nextd --state open "appshell"`, the same with `--state closed`,
`gh search prs --repo LarsArtmann/nextd --state closed "templ drift"`, and
`gh search issues --repo LarsArtmann/go-appkit --state open "nextd"`. Locally, nextd `TODO_LIST.md:36`
(row 69, open) names "Tailwind-v4 + templ drift legs in `scripts/verify.sh`".

**Gate 4, the change would fix it.** Stylesheet: the vendored entry scans the tree `go mod vendor` shipped,
`tc css check` fails a vendor tree that is not the pinned version (ADR `:170-174`), and the grep proves the
shell's classes (`README:346-349`). Guards: POST routes registered on the mux that `Mount` returns wrapped
(`ui/ui.go:58`) meet `MutationGuard`, and a POST without a token answers 403. Templ: a leg that regenerates
in a scratch copy with the pinned generator and diffs fails the battery on a stale `ui/*_templ.go` and
writes nothing under the daemon. Not claimed: that `tc css check` fails nextd's entry as it stands. It was
not run, and `isLibraryDirectory` accepts any directory whose `go.mod` names the library (templ-components
v1.28.0 `cmd/tc/css.go:969-985`), so the module-cache line may pass where the path exists; `README:330-332`
says the check "passes two layouts and nothing else". The first row stands on the layout and the missing
gate, not on a failing check.

## Ask

- [ ] **Stylesheet entry and gate**, owned by README "Stylesheets" (`:259-279`, `:327-349`) and skill
  `references/css-delivery.md`. Move the entry to the vendored layout, with `go mod vendor` ahead of the CSS
  step wherever CSS is compiled (`ui/` is one directory below `go.mod`, the depth the README's entry assumes,
  `:254-257`; `vendor/` is ignored at nextd `.gitignore:56`, the case `README:320-322` names); the template,
  the `sed` render and the tracked generated copy go. Add to `scripts/verify.sh` and CI:
  `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check`, the compile with the
  standalone binary, and `grep -o -F '.min-h-48' ui/static/app.css` until the templ-components release that
  learns appshell's inventory.
- [ ] **Guards**, owned by README "Nonce, CSP and CSRF" (`:518-525`, `:564-570`) and skill
  `references/guards.md:80-95`. Register `mountActions` on the mux that `Mount` returns wrapped. Keep the
  refused-POST test (`TestMutationGuardRejectsMissingToken`) and the nonce test
  (`TestMountDocumentSatisfiesItsCSP`) green, and add the POST through the full `Mount` handler that nextd's
  own list names (status document `:84`). Write down the posture `--ui-allow-public` implies
  (`references/guards.md:76-77`).
- [ ] **Templ generator**, owned by skill `references/templ-toolchain.md:33-45`. Add the templ drift leg to
  `scripts/verify.sh` and CI, shaped like go-appkit `scripts/check-templ-fresh.sh` (scratch copy, `fmt -fail`
  first, no write to the working tree), so that `STACK.md:36` becomes true.

Pin appshell v0.1.1 for the class inventory (`appshell-classes.txt`, `README:277`, `:303`): it is the version
the README names for the file, and it is not tagged at the time of writing.

## Not in this ask

This asks for conformance only and adds no feature; the plan of record for the fleet side is go-appkit
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md` (its task T22, `:523-529`).

Generated with Crush
````
