#!/usr/bin/env bash
# check-art-dupl.sh — clone-regression gate over the committed art-dupl
# baseline (SUPERB v9, 2026-10-18).
#
# The 2026-09-28 and 2026-10-18 audits adjudicated every clone group the
# detector reports at gate settings (`--type-aware -t 1`, default
# test-threshold): each remaining group is an ACCEPTED class (see AGENTS.md
# "Clone posture") or an accepted test-class variant. This gate makes that
# acceptance STANDING instead of prose: `art-dupl check` reports only clone
# groups whose hash is NOT in scripts/art-dupl-baseline.json, so
# NEW duplication fails the tag gate while the accepted classes stay green.
# (The baseline lives in scripts/ — NOT docs/reports/ — because .gitignore's
# any-depth `reports/` pattern silently eats that path; caught 2026-10-19
# when the pushed tree's guard referenced an untrackable file. Human-context
# snapshot: scripts/art-dupl-gate-snapshot-2026-10-18.txt.)
#
# Scope note: at default test-threshold (30 tokens) small test-file clones
# are below the gate — the periodic manual audit (`art-dupl . --type-aware
# -t 1 --test-threshold 1 --rich-text`) remains the deeper pass. Gate
# settings deliberately mirror go-etag's pre-release check (scripts/
# pre-release-check.sh §OQ8), the family precedent.
#
# Mode note (2026-11-13, dedup-to-zero session): the USER-mode pass (no
# --type-aware, `art-dupl --sort total-tokens -t 1`) reports a WIDER set
# (14 groups vs the gate's 8). A sweep must reconcile BOTH passes before
# re-baselining — a group visible only in user mode is still a real clone.
# The gate runs the commit CI pins, through `go run`, never a binary from
# PATH (v0.9.1-0.20261017225421-93432fd910fb, in lockstep with the install
# step of the CI job): a tag build lags commits and false-flags accepted
# groups (the 2026-10-19 art-dupl-gate incident), and so does a stale local
# build (2026-12-07: the v0.7.2 binary in ~/go/bin failed the gate on the
# very baseline it had been judged green with).
#
# Re-baselining (extract-or-accept): if a new group is INTENTIONAL, rerun
#   go run github.com/LarsArtmann/art-dupl/cmd/art-dupl@<the pin> baseline . \
#     --type-aware -t 1 --baseline-path scripts/art-dupl-baseline.json
# and refresh scripts/art-dupl-gate-snapshot-*.txt — and say why in the
# commit message. A baseline bump without a justification will be flagged in
# review. (scripts/ is deliberate: .gitignore's any-depth `reports/` pattern
# eats docs/reports/ — see the scope note above.)
#
# Snippet note (2026-12-09): scripts/_consumer-snippets/ holds package-less
# recipe bodies (no package clause on purpose: scripts/verify-consumer.sh
# splices them into a scratch main package). The pinned binary panics on
# such a file (nil pointer in syntax/golang.loadModuleTypeAware,
# typeinfo.go:213) instead of skipping it, so the directory is excluded
# here; the tool warns when the pattern matches nothing.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

baseline="scripts/art-dupl-baseline.json"
pin="github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.9.1-0.20261017225421-93432fd910fb"

if [ ! -f "$baseline" ]; then
	echo "FAIL: baseline $baseline missing — regenerate it (see this script's header)."
	exit 1
fi

out="$(mktemp)"
trap 'rm -f "$out"' EXIT

if ! GOFLAGS='' go run "$pin" check . --type-aware -t 1 --exclude-pattern '**/_consumer-snippets/*.go' --baseline-path "$baseline" >"$out" 2>&1; then
	echo "FAIL: new clone groups detected against the committed baseline:"
	sed -n '1,40p' "$out"
	echo ""
	echo "  fix: extract the duplication, or re-baseline DELIBERATELY (header of $0)"
	exit 1
fi

echo "OK: no new clone groups vs scripts/art-dupl-baseline.json (gate: --type-aware -t 1)"
