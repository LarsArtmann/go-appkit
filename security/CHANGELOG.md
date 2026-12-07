# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Changed

- Dependency sweep onto the 2026-12-07 family tags: core `v0.13.1` → `v0.14.0`
  (`httputil/endpoints` v0.1.0 becomes an indirect require; `go.yaml.in/yaml/v3`
  left the graph). No API change.

## [0.3.1] - 2026-12-07

### Changed

- Dependency sweep: `httputil` v1.8.0 → v1.9.0 (`go-etag/entitytag` +
  `go-etag/server` v0.6.2 indirect).

## [0.3.0] - 2026-11-21

### Changed

- Runtime: adopted `samber/lo` (v1.53.0, direct require) for the CSRF
  `"*"`-strip filter (`lo.Filter`) and the OriginCheck allowlist map build
  (`lo.SliceToMap`) — owner-authorized runtime-lo gate exercised
  2026-11-02; behavior identical (order-preserving filter, last-wins
  lowercased keys; `golang.org/x/text` joins as an indirect).
- Example-only `github.com/larsartmann/go-appkit` dependency → v0.12.0
  (tracks the latest core — the daemon's grouped dependabot bumps landed
  v0.9.0 then v0.12.0 in-tree; this entry records the shipped require;
  the security package itself still has zero appkit dependencies, so
  consumers are unaffected).

## [0.2.0] - 2026-09-29

### Added

- `example/` demo service: the full hardened chain (RateLimit →
  OriginCheck → APIKeyCSRFBypass(CSRF) → APIKeyAuth, per-route limiter
  instances, per-request CSP nonces, typed body limit, environment-tuned
  headers) on a real appkit service, with a curl walkthrough in the
  command doc comment — every documented status code verified live
  against the running demo.
- `THREAT_MODEL.md`: the per-battery threat → design → regression-test
  mapping, the chain-order rationale, composition proofs, and the known
  limits (shared-key auth is a gate, not an identity system).

### Changed

- The module go.mod now requires `github.com/larsartmann/go-appkit`
  v0.6.0 (erratum 2026-09-29: this entry originally said v0.5.1, but a
  post-tag dependency sweep had already bumped the tagged artifact to
  v0.6.0 — text corrected to match the shipped go.mod) — EXAMPLE-ONLY
  (the security package itself keeps zero appkit dependencies),
  mirroring the errorpages module's example pattern.
- Go directive 1.26.7 → 1.27.1 (repo-wide toolchain unification;
  `go doc -all` diff vs v0.1.0 is the package-doc paragraph above and
  nothing else).

## [0.1.0] - 2026-09-16

### Added

- First release of the security module (package `security`): opt-in HTTP
  security batteries ported from the CV production stack per the canonical
  battery spec (W2). API-key auth with GET/HEAD-only query fallback
  (`APIKeyAuth`), CSRF with the API-key bypass (`CSRF`, `APIKeyCSRFBypass`),
  keyed rate-limit profiles with a mandatory key cap and a 429-aborts-chain
  contract (`RateLimit`), origin checking (`OriginCheck`), typed body
  limits (`BodyLimit`), text/URL sanitization with the `&not=`→`¬=`
  bluemonday trap handled (`SanitizeText`, `SanitizeURL`), CSP nonce
  infrastructure + deterministic policy builder with eval NEVER grantable
  (`GenerateNonce`, `BuildCSP`, `AddNonceToScriptSrc`), and
  environment-tuned security headers with production-only HSTS
  (`SecurityHeaders`). All opt-in; nothing joins any default stack.

## License

PROPRIETARY — see [LICENSE](LICENSE).
