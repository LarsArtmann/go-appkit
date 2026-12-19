# Conformance ask: the nextd web UI against the three appshell README chapters

**Status:** DRAFT, not filed. Hand to the owner or to nextd's next session: landing it there is theirs.
Drafted 2026-12-09 for the module `github.com/LarsArtmann/nextd` (nextd `go.mod:1`), task T22 of
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md`. Another session edits nextd while this is written:
it was read twice, first at HEAD `59243ed` (14:10 CET), then at HEAD `97f00da` (14:46 to 14:58 CET);
the nextd quotes below are from `97f00da` unless a line says otherwise. Nothing was run there (no
generator, no `tc`, no Tailwind) and nothing was changed. `README` line numbers are those of go-appkit
`appshell/README.md` as committed at 14:03 CET (`af7aa0bcb`).

## Issue body

```markdown
> [!NOTE]
> This ask was drafted by GLM-5.4 via Crush from an AI-run investigation; it rides a general go-ahead for a
> task list that named it, so the text itself is unread.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## What differs from the blessed path

Paths without a repository are nextd's, at `97f00da`. The skill is go-appkit `.agents/skills/appshell/`.
nextd pins appshell v0.1.0 (`go.mod:10`).

| Row                                | What nextd does today                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | What appshell now documents                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Why it matters                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The stylesheet layout and its gate | Differs. A third layout, neither of the two blessed ones: the template `ui/app.css.in:28,31,34` holds `@source "__TC__";`, `@source "__APPSHELL__";` and `@import "__TC__/layout/styles/templ-components.css";`. `scripts/ui-css.sh:36` resolves the library with `go list -m -f '{{.Dir}}'` and `:43` renders the entry with `sed`, so `ui/app.css:28` reads `@source "/mnt/buildcache/go-mod/github.com/larsartmann/templ-components@v1.28.0";` and `:31` the same for `appshell@v0.1.0`. `ui/app.css` is tracked at `97f00da` with those lines although `.gitignore:65` lists it (its untracking was staged and not yet committed at 14:57 CET). Its drift leg is in the battery (landed on 2026-12-09 between the two reads: `scripts/verify.sh:67-73`, `scripts/gates.sh:39-45`); `tc css check` and a class grep are in no gate (`scripts/verify.sh:16-76`, `scripts/gates.sh:17-51`, both CI workflows), while `STACK.md:38` says "`tc css check` validates `@source` wiring". The artifact is right on 2026-12-09: `grep -o -F '.min-h-48' ui/static/app.css` prints `.min-h-48` (145,423 bytes). | `README:259-279`: after `go mod vendor`, one entry with `@source "../vendor/github.com/larsartmann/templ-components"`, the import of its `layout/styles/templ-components.css` and `@source "../vendor/github.com/larsartmann/go-appkit/appshell"`. `README:281-309`: the synced fallback, and "Use the vendored layout until then". `README:317-319`: never an `@source` into the Go module cache. `README:327-349`: `tc css check` in the verify gate, the standalone `tailwindcss` binary, the `.min-h-48` grep. Skill `references/css-delivery.md:49-63`. | ADR-0050 (`templ-components/docs/adr/0050-css-delivery-sync-and-verification.md:24`): "Every mistake in that hand-off is silent: a page renders unstyled and nothing fails." `README:317-319`: a module-cache path "carries one machine and one version and goes stale without a sign". `tc css check` fails a vendor tree that carries another version than `go.mod` pins (ADR `:170-174`) and gives a directory outside a vendor tree no version check (templ-components v1.28.0 `cmd/tc/css.go:455-459`). In nextd an exported `TW_SOURCES` replaces the `go.mod` lookup (`scripts/ui-css.sh:35-37`) and nothing compares it with the pin. |
| The guards                         | Conformed at `97f00da`. `ui/ui.go:59`: `return MutationGuard(cqrshtmx.RecommendedSecurityMiddleware()(mux)), nil` (one mux, one chain); `ui/ui.go:55` registers the three POST routes on that mux first (`mountActions(mux, deps)`). `ui/ui.go:72`: `Nonce: httputil.NonceFromRequest,`. `ui/guard.go:49`: `return httputil.CSRFMiddleware(cfg)(next)`. Nonce test: `ui/ui_test.go:216-255`. Refused-POST test against the guard: `ui/guard_test.go:89-96`. Through the full `Mount` handler: `ui/csrf_test.go:108-110` (POST /claim without the token header is 403) and `:121-122` (with it, 200). Open, a decision and not code: `ui_addr.go:30-32` lets `--ui-allow-public` bind off loopback while `ui/guard.go:36-38` sets `Secure: false` for "plain http on loopback".                                                                                                                                                                                                                                                                                                                            | `README:564-570` (hosts outside appkit): the cqrs-htmx chain, `httputil.NonceFromRequest`, `httputil.CSRFMiddleware` with an `httputil.CSRFConfig`. `README:518-525`: one mux and one chain; a mutating route never passes `Mount`; `Wrap` wraps page routes only. `README:527-562`: `TestMutationNeedsCSRFToken`. Skill `references/guards.md:88-95`: the two tests.                                                                                                                                                                                        | `README:521-523`: "nothing the shell does guards a mutation: you wrap it yourself." Skill `SKILL.md:65`: "A mutating route registered outside the CSRF wrapper: the refused-POST test." `references/guards.md:33-34`: a page from a second chain "carries a nonce the response header does not name, so its inline scripts do not run". `references/guards.md:76-77`: "a LAN or mobile UI changes the guard posture and waits for an owner gate."                                                                                                                                                                                             |
| The templ generator discipline     | Conformed on pin, output and the leg's presence; the leg's shape differs. `go.mod:7` `github.com/a-h/templ v0.3.1100` with `go.mod:130` `tool github.com/a-h/templ/cmd/templ`, the version appshell selects (go-appkit `appshell/go.mod:6`); the four `ui/pages_*_templ.go` are tracked and each says `// templ: version: v0.3.1100` at line 3. A drift leg is in the battery (landed on 2026-12-09 between the two reads): `scripts/verify.sh:54-65`, `scripts/gates.sh:27-38`. It runs `go tool templ generate` in the checkout and fails on the update count it parses from the output (`scripts/verify.sh:55-60`); no `fmt -fail` runs on the templates first (`dprint.json:3-8` covers json, yaml, markdown and dockerfile); neither CI workflow carries a templ step.                                                                                                                                                                                                                                                                                                                               | Skill `references/templ-toolchain.md:10-16` (rule 1, the `tool` directive) and `:33-45` (rule 4, the drift leg), shaped like go-appkit `scripts/check-templ-fresh.sh:17-28`: a scratch copy, `fmt -fail` first, "The working tree is never written" (`:27`). `SKILL.md:48` names the leg and `:77` lists it under the five checks that are never optional (`:73`).                                                                                                                                                                                           | `references/templ-toolchain.md:36-42`: the documented leg compares every generated file with the committed one, so "a missing or stale file fails"; nextd's leg passes when the output matches neither of its two patterns (`templ_updated` stays empty, `scripts/verify.sh:56-60`). `templ-toolchain.md:85-88`: daemon commit `e88e9e375` reformatted a template without regenerating its file and "nothing local noticed until CI went red". `templ-toolchain.md:60-62`: one library bump moves the generator under every consumer.                                                                                                         |

## Evidence

**Gate 1, nextd's source was read.** nextd moved between the two reads. At `59243ed` the three POST routes
were registered only by tests, the battery had no CSS or templ leg, and nextd's own status document said so
(`docs/status/2026-12-09_12-27_webui-phase-0-landed-phase-1-mid-flight.md:45`, `:47`, `:85-86`); at `97f00da`
its session had landed `ui/csrf_test.go`, `mountActions(mux, deps)` and both legs, so rows two and three
report what still differs, not what differed in the morning. Row one is unchanged: `ui/app.css:28` (the
module-cache `@source`), `scripts/ui-css.sh:43` (the `sed` that writes it), `scripts/verify.sh:67-73` (the
drift diff, no `tc css check`). Serving conforms: `ui/ui.go:56` registers `GET /app.css` and `:82` sets
`props.CSSPath = cssPath`, as `README:428-430` says. nextd's plan row T02
(`docs/planning/2026-12-08_22-16_nextd-webui-appshell-cqrshtmx-plan.html:1029`) meant an `@source` for
"vendored templ-components", done when "`tc css check` passes"; its list still carries "`tc css check` as a
named leg in the battery" (status document `:119`).

**Gate 2, the blessed path exists.** The three chapters are in go-appkit `appshell/README.md`: Stylesheets
`:239-349`, Runtime and assets `:351-430`, Nonce, CSP and CSRF `:432-570`; the skill routes to them
(`.agents/skills/appshell/SKILL.md:48-53`). They are committed in go-appkit (`af7aa0bcb`) and not tagged:
only `appshell/v0.1.0` exists (`git tag --list`), and the README of that tag has none of the three headings
(`git show appshell/v0.1.0:appshell/README.md`). v0.1.1 is the tag they are to ship with (task T12 of the
go-appkit plan, `docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md:410-412`; the README names it for
the class inventory, `:277`, `:303`); that task is "not started" (`:616`) and `appshell/CHANGELOG.md:10-25`
has `[Unreleased]` and `[0.1.0]` only.

**Gate 5, nothing asks this already: not searched.** Searching and filing are the owner's act. To run before
landing: `gh search issues --repo LarsArtmann/nextd --state open "appshell"`, the same with `--state closed`,
`gh search prs --repo LarsArtmann/nextd --state closed "templ drift"`, and
`gh search issues --repo LarsArtmann/go-appkit --state open "nextd"`. Locally, nextd `TODO_LIST.md:36`
(row 69, open) names "Tailwind-v4 + templ drift legs in `scripts/verify.sh`"; it does not name a layout.

**Gate 4, the change would fix it.** Stylesheet: the vendored entry scans the tree `go mod vendor` shipped,
`tc css check` fails a vendor tree that is not the pinned version (ADR `:170-174`), and the grep proves the
shell's classes (`README:346-349`). Guards: conformed; what remains is the written posture for
`--ui-allow-public`. Templ: a leg of the documented shape fails on an unformatted template (`fmt -fail` runs
first) and on a stale file whatever the generator prints, where the present leg passes when it cannot parse
the output (`scripts/verify.sh:56-60`). Not claimed: that `tc css check`
fails nextd's entry as it stands. It was not run, and `isLibraryDirectory` accepts any directory whose
`go.mod` names the library (templ-components v1.28.0 `cmd/tc/css.go:969-985`), so the module-cache line may
pass where the path exists; `README:330-332` says the check "passes two layouts and nothing else"
(a correction of that sentence was written into the go-appkit working tree on 2026-12-09 at 16:10,
so it names the checkout case by the time this is read). The first
row stands on the layout and the missing gate, not on a failing check.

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
      `references/guards.md:88-95`. Already conformed at `97f00da`; keep the refused-POST tests
      (`TestMutationGuardRejectsMissingToken`, `TestMutationGuardEndToEnd`) and the nonce test
      (`TestMountDocumentSatisfiesItsCSP`) green, and write down the posture `--ui-allow-public` implies
      (`references/guards.md:76-77`).
- [ ] **Templ generator**, owned by skill `references/templ-toolchain.md:33-45`. Bring the drift leg to the
      documented shape, that of go-appkit `scripts/check-templ-fresh.sh`: a scratch copy, `fmt -fail` first, a
      comparison of the generated files that does not depend on the generator's message; and carry it in CI.

Pin appshell v0.1.1 for the class inventory (`appshell-classes.txt`, `README:277`, `:303`): it is the version
the README names for the file, and it is not tagged at the time of writing.

## Not in this ask

This asks for conformance only and adds no feature; the plan of record for the fleet side is go-appkit
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md` (its task T22, `:523-529`).

Generated with Crush
```

## Addendum 2026-12-19 (the post-release deltas, from the v0.2.0 release session)

Three facts moved since this ask was drafted; fold them at filing time:

1. **Row 1 (stylesheet):** the companion inventories now EXIST on a green, mergeable branch — templ-components PR [#112](https://github.com/LarsArtmann/templ-components/pull/112) (`feat/tc-css-companion-inventories`, checks 11 pass / 0 fail / 0 pending on `5e8fe7bc`, union clone baseline 145 groups); `tc css check` becomes real once the owner merges and cuts the release. appshell ships the consumer-side half already: `appshell-classes.txt` with its freshness test (`TestClassInventoryFreshness`) since appshell v0.1.1.
2. **Row 2 (guards):** preset v0.2.0 (tagged 2026-12-19, proxy-served) ships the composed batteries as one switch — nonce + CSP named by the header it sends, ahead of the CSRF guard, under `Config.Security{Enabled: true, Profile: standard}` (`preset/config.go` §SecurityConfig, §UIConfig; pinned by `preset/ui_test.go`'s profile table). nextd's conformed posture stays as this ask records it; the preset shape is the reference implementation if nextd ever prefers one switch.
3. **Row 3 (templ):** the go-appkit incident record this ask cites is now also indexed in `docs/status/2026-12-16_08-25_manager-session-report-t19-done-pr112-green-master-tip-red-on-my-clone-groups-what-i-forgot.md` §f; the `check-templ-fresh.sh --self-test` contract (one green leg, two born-red legs) is unchanged.
