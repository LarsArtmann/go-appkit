#!/usr/bin/env bash
# Foreign-tag guard (2026-12-03 incident). 1030 go-cqrs-lite tags sat in this
# checkout beside this repo's own 78, and every `git push --tags` (which is
# what `git town sync` runs) tried to upload the sibling's history: GitHub
# answered 500 on each ref, the sync stayed interrupted, and the release tag
# cqrs/v0.11.0 could not leave the checkout for hours while master already
# pinned it (three red CI runs). A polluted checkout blocks every release
# made from it, so the state is a guard, not a habit.
#
# This repo's tag grammar is exactly two shapes:
#     v<X>.<Y>.<Z>          core (the root module)
#     <dir>/v<X>.<Y>.<Z>    a satellite, <dir> = a go.work member directory
# Legs:
#   1. GRAMMAR (offline, definite): any other name FAILS.
#   2. ORPHAN (needs origin): a grammar-shaped tag that is neither on origin
#      nor reachable from a local branch head FAILS. A sibling repo that
#      shares this repo's early history can leave root tags like `v4.0.0`
#      here as objects; the name alone cannot tell them from core tags.
#   3. RELEASE WINDOW: a grammar-shaped tag that is not on origin but sits on
#      a local branch is the normal tag-to-push window (loud NOTE, the same
#      posture as check-pin-drift.sh).
# Offline, legs 2 and 3 degrade to one NOTE; leg 1 never needs the network.
#
# Fix when red: do NOT push from this checkout. Cross-check the names AND the
# SHAs against the owning repo, back the list up outside the repo, then
# delete by name and re-run:
#     git for-each-ref --format='%(refname:short)%09%(objectname)%09%(*objectname)' \
#         refs/tags > ~/.local/state/go-appkit-tags-<date>.tsv
#     git tag -d <name>...
#
# Venues: scripts/pre-tag-checks.sh, scripts/tag-module.sh, .githooks/pre-push.
# CI needs no twin: a CI checkout only ever sees origin's tags.
#
#   ./scripts/check-foreign-tags.sh              # the guard
#   ./scripts/check-foreign-tags.sh --self-test  # born-red proof in a scratch clone
#
# Exit codes: 0 green · 1 foreign tag(s) found · 2 usage.

# shellcheck shell=bash

set -euo pipefail

usage() {
	echo "usage: $0 [--self-test]   (fail when this checkout carries tags that are not this repo's)"
}

self_test=0
for arg in "$@"; do
	case "$arg" in
	--self-test) self_test=1 ;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		usage >&2
		exit 2
		;;
	esac
done

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

# --- self-test: a scratch clone whose origin is this repo (file transport, no network)
selftest() {
	local repo orphan
	repo="$scratch/repo"
	cp "$root/scripts/check-foreign-tags.sh" "$repo/scripts/"
	local guard="$repo/scripts/check-foreign-tags.sh"

	expect() { # expect <label> <exit> ; runs the guard, compares the exit code
		local label="$1" want="$2" got
		if last_out="$(bash "$guard" 2>&1)"; then got=0; else got=$?; fi
		if [[ "$got" != "$want" ]]; then
			echo "self-test FAIL: $label: expected exit $want, got $got" >&2
			printf '%s\n' "$last_out" >&2
			return 1
		fi
		echo "self-test ok: $label (exit $got)"
	}

	expect "clean clone" 0

	git -C "$repo" -c tag.gpgSign=false tag storage/v4.9.9 HEAD
	expect "grammar leg: storage/v4.9.9" 1
	if ! grep -q 'storage/v4.9.9' <<<"$last_out"; then
		echo "self-test FAIL: the grammar verdict does not name storage/v4.9.9" >&2
		return 1
	fi
	git -C "$repo" tag -d storage/v4.9.9 >/dev/null

	local orphan
	orphan="$(git -C "$repo" commit-tree -m 'orphan' 'HEAD^{tree}')"
	git -C "$repo" -c tag.gpgSign=false tag v9.9.8 "$orphan"
	expect "orphan leg: v9.9.8" 1
	if ! grep -q 'v9.9.8' <<<"$last_out"; then
		echo "self-test FAIL: the orphan verdict does not name v9.9.8" >&2
		return 1
	fi
	git -C "$repo" tag -d v9.9.8 >/dev/null

	git -C "$repo" -c tag.gpgSign=false tag v9.9.9 HEAD
	expect "release window: v9.9.9 on a branch" 0
	if ! grep -q 'v9.9.9 is LOCAL-ONLY' <<<"$last_out"; then
		echo "self-test FAIL: the release-window NOTE for v9.9.9 is missing" >&2
		return 1
	fi
	git -C "$repo" tag -d v9.9.9 >/dev/null

	expect "clean again" 0
}

scratch=""
last_out=""
if ((self_test)); then
	scratch="$(mktemp -d /tmp/go-appkit-foreign-tags-XXXXXX)"
	trap 'rm -rf "$scratch"' EXIT
	git clone --quiet --shared "$root" "$scratch/repo" >&2
	selftest
	exit $?
fi

status=0
note() { echo "NOTE: $*"; }

# --- tag grammar from go.work ------------------------------------------------
# Core (".") plus every member directory except integration (never released by
# charter, so it has no tag shape). MUST stay in lockstep with tag_pattern()
# in scripts/check-pin-drift.sh.
sat_re="$(awk '/^use \(/{f=1; next} /^\)/{f=0} f && NF && $1 !~ /^\/\// {print $1}' go.work | sed -e 's#^\./##' -e '/^\.$/d' -e '/^integration$/d' | paste -sd'|' -)"
if [[ -z "$sat_re" ]]; then
	echo "FAIL: go.work has no satellite member directories; the tag grammar is unparseable"
	exit 1
fi
grammar_re="^(v[0-9]+\.[0-9]+\.[0-9]+|(${sat_re})/v[0-9]+\.[0-9]+\.[0-9]+)$"

# --- origin tag state (one roundtrip) ----------------------------------------
origin_tags="$(git ls-remote --tags origin 2>/dev/null | sed -n 's|.*[[:space:]]refs/tags/\([^^]*\)$|\1|p' || true)"
origin_reachable=1
if [[ -z "$origin_tags" ]]; then
	note "origin unreachable (ls-remote failed): orphan and release-window legs skipped, the grammar leg still holds"
	origin_reachable=0
fi

heads="$(git for-each-ref --format='%(objectname)' refs/heads)"

# --- classify every local tag ------------------------------------------------
foreign=()
window=0
count=0
while IFS= read -r name; do
	count=$((count + 1))
	if [[ ! "$name" =~ $grammar_re ]]; then
		foreign+=("$name (outside this repo's tag grammar)")
		continue
	fi
	if ((origin_reachable == 0)); then
		continue
	fi
	if grep -qxF "$name" <<<"$origin_tags"; then
		continue
	fi
	commit="$(git rev-parse --verify --quiet "${name}^{commit}" || true)"
	reachable=0
	if [[ -n "$commit" ]]; then
		while IFS= read -r head; do
			if git merge-base --is-ancestor "$commit" "$head" 2>/dev/null; then
				reachable=1
				break
			fi
		done <<<"$heads"
	fi
	if ((reachable)); then
		window=$((window + 1))
		note "$name is LOCAL-ONLY (not yet on origin): release window, push before consumers can resolve it"
	else
		foreign+=("$name (neither on origin nor reachable from a local branch)")
	fi
done < <(git for-each-ref --format='%(refname:short)' refs/tags)

if ((${#foreign[@]} > 0)); then
	echo "FAIL: ${#foreign[@]} of $count local tag(s) are not this repo's (every 'git push --tags' and 'git town sync' would try to upload them):"
	printf '  %s\n' "${foreign[@]:0:20}"
	if ((${#foreign[@]} > 20)); then
		printf '  ... and %d more\n' $((${#foreign[@]} - 20))
	fi
	echo "Fix: do not push from this checkout. Cross-check names AND SHAs against the owning repo, back the list up (header of this script), 'git tag -d <name>' each, then re-run."
	exit 1
fi

if ((origin_reachable)); then
	echo "OK:   $count local tag(s) all belong to this repo ($window local-only, on a branch)"
else
	echo "OK:   $count local tag(s) all match the tag grammar (origin legs skipped)"
fi
exit "$status"
