#!/usr/bin/env bash
# Pre-tag gate (post-mortem of flightrecorderhealth v0.1.4, 2026-09-29).
# v0.1.4 shipped `go 1.27` because BuildFlow's normalize step downgraded the
# directive AFTER the last green guard probe and BEFORE `git tag`; nothing
# re-ran the guards between the automation run and the tag. This script makes
# the guard-before-push sequence mechanical. Run it AFTER `git tag` and
# BEFORE `git push`:
#
#   git tag -a <tag> -m "..."
#   ./scripts/pre-tag-checks.sh <tag>   # <- this must be green
#   git push origin <tag>               # the tags leave first
#   ./scripts/wait-for-proxy.sh <module>@<version>   # then the proxy answers
#   git push origin master              # and master is last (2026-12-07)
#
# Multi-tag waves (2026-10-12): pass every tag of the wave — the standing
# guards run ONCE, then each TAGGED ARTIFACT is asserted. An
# 8-tag wave is one gate run, not eight:
#
#   ./scripts/pre-tag-checks.sh v0.9.0 health/v0.2.0 ...
#   git push origin v0.9.0 health/v0.2.0 ...   # tags, proxy wait, then master
#
# Checks:
#   1. The standing guards: the loop in section 1 IS the list. Prose carries
#      no count and no copy of it on purpose (the "TEN" that stood here went
#      stale twice). Venue matrix (SUPERB v10 M14): FAST+OFFLINE guards run in all three
#      venues (pre-commit where wired, this gate, CI); SLOW/NETWORK guards
#      (consumer-claims needs the sibling clone, gosum-canonical an isolated
#      proxy cache) run HERE ONLY; TOOL-BINARY guards run in CI only
#      (golangci-config-verify + structure-linter [private binary, rides
#      ci-preflight]); art-dupl runs here + CI (fast once installed).
#      2026-10-18 additions: sse-protocol is an offline grep (test
#      broadcasts must sync on SubscriberCount); gosum-canonical resolves
#      every module's deps through an ISOLATED cache against proxy+sumdb (the
#      2026-10-14 pre-re-tag-hash incident class — slow by design, needs
#      network like pin-drift); art-dupl (SUPERB v9) fails on clone groups
#      not in scripts/art-dupl-baseline.json. 2026-11-02 additions
#      (SUPERB v10): routed-destinations — every "→ routed …" marker in the
#      living docs must resolve (the dead-pointer class the docs-health pass
#      hand-fixed eight instances of); golangci-configs joined so schema
#      drift cannot ship in a tag either (it was CI-only since SUPERB v7).
#      The module-inventory freshness guard rides the loop since SUPERB v17
#      T11 (origin-truth design keeps it green through the tag window; the
#      post-push re-run lands the updated row). 2026-12-04 addition:
#      foreign-tags (the 2026-12-03 incident: 1030 sibling-repo tags sat in
#      this checkout and every `git push --tags` died on a GitHub 500 per
#      ref; the grammar leg is offline, the orphan leg needs origin and
#      degrades to a NOTE without it). 2026-12-07 addition: templ-fresh,
#      the local twin of the CI job (a format pass rewrote a template
#      without regenerating its output and nothing local noticed).
#   1a. SELF-PROTECTION (2026-12-04): scripts/check-git-mutation-in-substitution.sh
#      runs first; a guard that prints a git command must hold it as text (the
#      2026-11-06 to 2026-12-04 pushing hint in check-gosum-canonical.sh).
#   1b. PUSH ORDER (2026-12-04): scripts/check-push-order.sh master <tags>.
#      Every go-appkit tag that master's integration/go.mod pins must be on
#      origin or among the tags passed here, which are the ones the push
#      carries. The 2026-12-03 incident pushed master four times with a pin
#      to a tag that existed in one checkout only (three red CI runs).
#   1c. HOOK WIRING (2026-12-04, WARN only): scripts/install-hooks.sh --check.
#      When the tracked .githooks/ stack is inert in this checkout, the
#      pre-push tag guards do not fire at the push itself; this gate still
#      runs both legs, so the warning never blocks a tag.
#   2. Each TAGGED ARTIFACT's go.mod (git show <tag>:…, not the working tree):
#      go directive at or above the PUBLISHED floor (the root go.mod line,
#      `go 1.27` since the 2026-11-22 owner reset; same floor source as
#      check-go-directives.sh, fixed there 2026-11-23). Patch levels above
#      the floor are dependency-forced by tidy: check-go-tidy-stable.sh is
#      the authority for the exact value. Until 2026-12-03 this gate read
#      the floor from go.work (the max member directive, 1.27.4) and
#      falsely failed every tidy-stable satellite below it, cqrs/v0.11.0
#      at `go 1.27.2` included. No `toolchain` directive, and no
#      filesystem `replace` (tag hygiene: working-tree replaces used for
#      cross-repo debugging must never ship).
#   3. Each TAGGED ARTIFACT's CHANGELOG (its own tree) carries a
#      `## [<version>] - <tag date>` section — the release-ritual dating
#      rule as code (check-tagged-changelogs.sh, issue54 §f31).
#      2026-11-06 additions: module-licenses + features-claims join the
#      FAST+OFFLINE standing-guard set; the release-window rule in
#      check-pin-drift makes the tag→push window green (loud NOTEs, not
#      reds).

set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

if [[ $# -lt 1 ]]; then
	echo "usage: $0 <tag> [<tag>...]   (run AFTER git tag, BEFORE git push)"
	exit 2
fi
tags=("$@")

status=0
fail() {
	echo "FAIL: $*"
	status=1
}

# --- 1) Standing guards -----------------------------------------------------
for guard in check-git-mutation-in-substitution.sh check-go-directives.sh check-go-tidy-stable.sh check-agents-deps.sh check-pin-drift.sh check-foreign-tags.sh check-dependabot-parity.sh check-workspace-charter.sh check-routed-destinations.sh check-status-index.sh check-golangci-configs.sh check-consumer-claims.sh check-sse-protocol.sh check-gosum-canonical.sh check-art-dupl.sh check-templ-fresh.sh check-module-licenses.sh check-features-claims.sh check-response-drain.sh check-module-inventory.sh; do
	echo "== $guard =="
	if ! "./scripts/$guard"; then
		fail "$guard failed — fix before pushing ${tags[*]}"
	fi
done

# --- 1b) Push order: no pin leaves before its tag (2026-12-04). The master
#        tip about to be pushed is judged from its COMMITTED tree, with the
#        tags this gate runs for as the tags the push carries.
echo "== check-push-order.sh (master, ${tags[*]}) =="
if ! ./scripts/check-push-order.sh master "${tags[@]}"; then
	fail "check-push-order.sh failed: push the pinned tag(s) first (git push origin ${tags[*]}), then wait for the proxy and push master; never master alone"
fi

# --- 1c) Hook wiring (WARN only): the pre-push leg of the two tag guards
#        runs only when .githooks/ is reachable from the effective hooks
#        directory of this checkout. The gate above ran both legs regardless.
if ! hook_verdict="$(./scripts/install-hooks.sh --check 2>&1)"; then
	echo "WARN: $hook_verdict"
	echo "WARN: the .githooks/ guards run on no commit and no push from this checkout"
else
	echo "$hook_verdict"
fi

# --- 2) Tagged artifacts -----------------------------------------------------
for tag in "${tags[@]}"; do
	if ! git cat-file -e "${tag}^{commit}" 2>/dev/null; then
		fail "tag $tag does not exist locally (git tag first)"
		continue
	fi

	case "$tag" in
	v[0-9]*) module_dir="" ;;
	*/)
		fail "tag $tag ends with a slash — malformed module tag"
		continue
		;;
	*) module_dir="${tag%/v*}" ;;
	esac
	gomod_path="${module_dir:+$module_dir/}go.mod"

	tagged_go="$(git show "$tag:$gomod_path" 2>/dev/null | sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' | head -n1 || true)"
	# PUBLISHED floor = the root go.mod directive (owner reset 2026-11-22), NOT
	# go.work: go.work carries the max member directive and would reject every
	# tidy-stable satellite below it. Mirrors check-go-directives.sh.
	floor="$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' go.mod | head -n1)"
	if [[ -z "$floor" ]]; then
		fail "root go.mod has no parseable 'go <version>' directive (the published floor)"
		continue
	fi
	if [[ -z "$tagged_go" ]]; then
		fail "$tag:$gomod_path has no parseable 'go <version>' directive"
	elif [[ "$(printf '%s\n%s\n' "$floor" "$tagged_go" | sort -V | head -n1)" != "$floor" ]]; then
		fail "$tag:$gomod_path declares go $tagged_go, BELOW the published floor go $floor (root go.mod); raise it to the floor (above-floor patch levels are dependency-forced by tidy and allowed)"
	else
		echo "OK:   $tag:$gomod_path declares go $tagged_go (published floor $floor)"
	fi

	tagged_toolchain="$(git show "$tag:$gomod_path" 2>/dev/null | sed -n 's/^toolchain go\([0-9][0-9.]*\)$/\1/p' | head -n1 || true)"
	if [[ -n "$tagged_toolchain" ]]; then
		fail "$tag:$gomod_path carries a toolchain directive — this repo's mechanism is the GOTOOLCHAIN prefix"
	fi

	tagged_replace_fs="$(git show "$tag:$gomod_path" | sed -n 's/^replace .*=> \(....*\)/\1/p' | grep -Ev '^github|^golang.org|^google|^gopkg.in' || true)"
	if [[ -n "$tagged_replace_fs" ]]; then
		fail "$tag:$gomod_path carries a filesystem replace: $tagged_replace_fs — remove before tagging (tag hygiene)"
	fi
done

# --- 3) Tagged CHANGELOGs (issue54 §f31): each tagged artifact's own tree
#        must carry a CHANGELOG section dated for the release.
if ! ./scripts/check-tagged-changelogs.sh "${tags[@]}"; then
	fail "tagged-changelogs failed — date the module CHANGELOG before pushing ${tags[*]}"
fi

if ((status == 0)); then
	echo "PRE-TAG GATE GREEN: ${tags[*]} safe to push"
fi
exit "$status"
