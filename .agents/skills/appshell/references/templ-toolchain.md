# The templ toolchain

How the templ generator is pinned and its output kept fresh: four rules with their commands, the
cost a templ bump charges a consumer, and the three pitfalls other repositories of this fleet paid
for. Run no generator from memory and never the bare CLI: every command here names the pinned
version.

## The four rules

1. **Pin the generator with a `tool` directive in go.mod, at the version the module graph selects.**
   The directive names the generator package, the require line names the version. The fleet's
   service scaffold carries the directive line `tool github.com/a-h/templ/cmd/templ`
   (go-service-template `go.mod`), and the module that owns the templates requires the generator
   version: appshell requires `github.com/a-h/templ v0.3.1100` (go-appkit `appshell/go.mod`). Run
   the pinned generator through that directive: the scaffold regenerates with
   `go tool templ generate` (go-service-template `AGENTS.md`).

2. **Commit the generated files (`*_templ.go`).** The module proxy serves a tag's source exactly as
   it is and never runs the generator, so a tag without its generated files leaves every consumer
   with code that does not compile. What a consumer does with its own generated files is a separate
   rule and this file does not restate it: the installed `templ-components` skill owns that rule,
   in its consumer guide section "Consumer `_templ.go` guidance".

3. **Format first, generate in the same change.** The generator does not format, so a `.templ` file
   that lands unformatted is rewritten by the next format pass while its generated file stays old.
   Run the two commands of go-appkit's appshell bullet in one change:

```bash
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@v0.3.1100 fmt .
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate
```

4. **Keep a drift leg: a gate that fails when a committed generated file is not what the pinned
   generator writes.** In go-appkit that gate is `scripts/check-templ-fresh.sh`, the local twin of
   the CI `templ-fresh` job; it rides `scripts/verify-all.sh` and the pre-tag gate. In order, it
   takes every tracked `*.templ` file, groups it under the nearest ancestor directory with a
   `go.mod`, and per module: reads the pinned version from that module's `go.mod` (a module with no
   `github.com/a-h/templ` require fails: no pinned generator), copies the templates into a scratch
   directory (the working tree is never written), runs `fmt -fail` on the copies first (a format
   failure is reported alone, with its fix line), runs `generate` there, then compares every
   generated file with the committed one; a missing or stale file fails. Exit codes: 0 fresh, 1
   stale or unformatted (or a template module with no pinned generator), 2 usage. Invoke it plain,
   `scripts/check-templ-fresh.sh`, for every module that tracks `*.templ` files. It has a self-test
   flag: `scripts/check-templ-fresh.sh --self-test` proves the green leg and two born-red legs, an
   appended line in a generated file and an unformatted template.

## The lockstep tax

The pins, measured on 2026-12-09:

- appshell v0.1.0 requires templ `v0.3.1100` (go-appkit `appshell/go.mod`).
- templ-components v1.28.0 requires templ `v0.3.1100` (the module-cache copy
  `/mnt/buildcache/go-mod/github.com/larsartmann/templ-components@v1.28.0/go.mod`).
- templ-components' working tree requires templ `v0.3.1118`
  (`/home/lars/projects/templ-components/go.mod`); its own docs name `v0.3.1118` as the version the
  library generates with (templ-components `docs/cli.md`).

Why a bump travels: appshell's `STACK.md` row "Component generator/runtime" pins templ as "the
version templ-components v1.28.0 selects and generates with (measured on a fresh module graph)" and
sets the revisit trigger "when templ-components moves its pin". appshell follows the library, the
consumer follows appshell: one library bump moves the generator under every consumer, and a
consumer whose committed generated files match only the old generator fails the drift leg.

What a consumer does on a bump, in order (then commit the bump and the regenerated files as one
change):

```bash
go get github.com/a-h/templ@<version>
cd <module> && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@<version> fmt .
cd <module> && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@<version> generate
```

`go get` moves the require, and the `tool` directive resolves the generator at that require's
version (go-service-template `AGENTS.md`); `<version>` is the one the bumped graph selects, the
same value the drift leg reads from `go.mod`.

## Three pitfalls

- An ambient generator: the templ CLI on this machine prints v0.3.1123, which is no upstream tag;
  never commit its output (go-appkit `AGENTS.md`, appshell module bullet).
- A pin that follows the machine CLI instead of the module graph: the generator version is the
  `github.com/a-h/templ` require of the module that owns the templates, never the CLI on `PATH`, so
  format and regenerate with the pinned version (go-appkit `docs/agents/module-details.md`,
  appshell Gotchas).
- Ignored generator output: daemon commit `e88e9e375` reformatted `appshell/frame.templ` without
  regenerating `frame_templ.go`, and nothing local noticed until CI went red; the lesson: a changed
  `*.templ` file needs its `_templ.go` regenerated in the same change (go-appkit `AGENTS.md`,
  gotcha "Claims before tag under a live daemon").
