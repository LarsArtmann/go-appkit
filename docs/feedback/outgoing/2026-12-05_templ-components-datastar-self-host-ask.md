Filed 2026-12-05 as LarsArtmann/templ-components#108: https://github.com/LarsArtmann/templ-components/issues/108
Drafted: 2026-12-05 · for LarsArtmann/templ-components

## Title

datastar: self-hosted runtime source next to `layout.HTMXSelfHost` (embed the pinned `go-datastar/static` bundle)

## Body

````markdown
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## Problem

`datastar.SDKScript` has no self-hosted source: it loads a URL, jsDelivr by default, and a `script-src 'self'` policy blocks that default. **Proposal: a self-hosted Datastar source next to `layout.HTMXSelfHost`**, rendering the pinned `go-datastar/static` bundle from the library. htmx already works that way: `layout.HTMXSelfHost` (`layout/embed.go:30` at v1.28.0) renders the embedded copy inline (`htmxSelfHostComponent`, `layout/embed.go:47-61`, used at `layout/base.templ:283-284`) and is what `DefaultPageProps` sets (`layout/base_templ.go:223`).

## Evidence

The only self-hosting path is the `Src` override: `scriptSrc` returns `props.Src` when set and the CDN URL otherwise (`datastar/sdk_script.go:36-42`), and the documented route is the app serving the file itself (`datastar/doc.go:22-32`).

```go
// datastar/version.go:54,79 (v1.28.0); the default version is defaultDatastarVersion (sdk_script.go:29)
defaultDatastarCDNBase = "https://cdn.jsdelivr.net/gh"
return resolveDatastarCDN(cdnBase) + "/" + datastarRepoPath + "@" + string(v) + "/" + datastarBundlePath
```

The bundle is one import away. The module requires `go-datastar/static v0.8.0` (`datastar/go.mod:7`), `DatastarVersion1_0_4` is `static.Version1_0_4` (`datastar/version.go:20`), and the package exposes the bytes: `const Version = "1.0.4"` at `static/static.go:21`, `func Bytes() []byte` at `:66`. CDN URL and bundle already share one version constant; only the render path for the bytes is missing. `master` `d20c9aab` has none either.

## Ask (proposal)

**An exported sentinel for `SDKScriptProps.Src`** (say `datastar.SelfHost`) that renders `static.Bytes()` inline in a `<script type="module">` with the same omit-empty nonce rule as `htmxSelfHostComponent` and no preconnect: `@datastar.SDKScript(datastar.SDKScriptProps{Src: datastar.SelfHost, Nonce: nonce})`. If inlining the 33,553-byte module is not what you want, an exported component or handler that serves the bundle from the library would do the same job; the sentinel mirrors the htmx precedent.

Unchanged either way: the CDN default of `DefaultSDKScriptProps()` and the `Src` override.

## What it unlocks

A consumer that composes pages over `layout.Base` (I am writing such a shell) can treat both runtimes the same: htmx from `layout.HTMXSelfHost`, Datastar from the library's embedded copy, no CDN host in `script-src`, no `datastar.js` in the app's tree. Today that shell has to reject a Datastar-enabled configuration without an app-given URL at build time, and the rule exists only because of this gap.

💘 Generated with Crush
````

## Manager notes

Verified 2026-12-05, read-only (module cache `github.com/larsartmann/templ-components/datastar@v1.28.0`, `.../templ-components@v1.28.0`, `github.com/larsartmann/go-datastar/static@v0.8.0`):

- `datastar/sdk_script.go:29` (`Version: defaultDatastarVersion`), `:36-42` (`scriptSrc`); `datastar/version.go:20` (`DatastarVersion1_0_4` from `static.Version1_0_4`), `:46` (`defaultDatastarVersion`), `:54` (`defaultDatastarCDNBase`), `:73-79` (`datastarScriptURL`); `datastar/doc.go:22-32` (documented self-hosting: the app serves `static.Bytes()`); `datastar/go.mod:7` (`go-datastar/static v0.8.0`).
- `layout/embed.go:30` (`HTMXSelfHost = \"self\"`), `:47-61` (`htmxSelfHostComponent`); `layout/base.templ:283-284` and `layout/base_templ.go:602-603` (use); `layout/base_templ.go:223` (`DefaultPageProps` sets `HTMXSrc: HTMXSelfHost`).
- `static/static.go:21` (`Version = "1.0.4"`), `:60-61` (`//go:embed datastar.js`), `:66` (`Bytes()`). The design note cites the same lines; none had to be corrected.
- Not in the body: the htmx embed/CDN version alignment (checked anyway: embedded `layout/static/htmx.min.js:73` carries `2.0.10`, `layout/sri.go:13` pins `HTMXVersion2_0_10`).
- Gate 5: `gh search issues --repo LarsArtmann/templ-components "datastar self-host"` empty; `gh issue list --state all --search datastar` lists #7, #18, #24, #27, #94, #96, none about a self-hosted source; closed-issue search for "self-host" and closed PR search for "datastar" show only the v0.7.0 static bumps (#98, #99). `origin/master` `d20c9aab` (2026-12-01, local clone, no fetch) uses `static.Bytes` only in tests and docs.
- The checker lives in the skill, not this repository: `go run /home/lars/.config/crush/skills/github-voice/scripts/check-draft/check-draft.go` (`scripts/check-draft/check-draft.go` does not exist here).
- Design note `docs/planning/2026-12-03_ui-composition-shell-design-note.md` §7 item 4 lists this as "candidate, not filed" and should be updated by the owner.
