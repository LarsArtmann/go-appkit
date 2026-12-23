#!/usr/bin/env bash
# Claims-before-push guard (2026-12-07): no FEATURES version claim leaves
# before its tag.
#
# Damage class (2026-12-07): master was pushed carrying "Shipped through
# appshell **v0.1.0**" in FEATURES.md while no appshell tag existed. The
# module README told consumers to `go get …/appshell@v0.1.0`, which answered
# "unknown revision", and two CI guards stayed red until the tag landed hours
# later. The claim guards ran at the tag gate and in CI only; nothing stood at
# the push itself. .githooks/pre-push calls this for every master push.
#
# Usage:
#   scripts/check-claims-before-push.sh <master-sha> [<tag>...]
#   scripts/check-claims-before-push.sh --self-test
#
# It judges the PUSHED commit's FEATURES.md (git show <sha>:FEATURES.md), not
# the working tree's, through scripts/check-features-claims.sh with the two
# environment overrides that script documents: CLAIMS_FEATURES_FILE (the
# exported claims) and CLAIMS_TAG_ALLOWLIST (the tags a consumer can resolve
# the moment the push lands: every tag on origin plus the tags this push
# carries). A local-only tag that is not in the push backs no claim. Offline,
# the allowlist leg degrades to a NOTE and every local tag counts (a push
# needs the network, so nothing can hide).
#
# Two claim surfaces of the pushed commit are judged (2026-12-08): the
# "Shipped through" lines of FEATURES.md, and the "Latest per module:"
# sentence of AGENTS.md, whose "<name> vX.Y.Z" pairs are turned into the same
# claim lines before the guard sees them; a pair of another shape, or a
# sentence without a version, is a FAIL, never a skip). The same-day incident:
# the agent notes claimed appshell v0.1.0 while the tag did not exist, and this guard
# read only FEATURES.
#
# Exit codes: 0 green · 1 a claim is ahead of its tag (or the commit carries
# no FEATURES.md) · 2 usage.

set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

if [[ "${1:-}" == "--self-test" && $# -eq 1 ]]; then
	mode=self-test
elif (($# >= 1)) && [[ "$1" != -* ]]; then
	master_sha="$1"
	shift
	tags=("$@")
	mode=run
else
	echo "usage: $0 <master-sha> [<tag>...] | --self-test" >&2
	exit 2
fi

scratch="$(mktemp -d /tmp/go-appkit-claims-XXXXXX)"
trap 'rm -rf "$scratch"' EXIT

# origin_tags prints the tag names on origin, peeled entries excluded (the
# filter scripts/module-inventory.sh and scripts/check-pin-drift.sh use).
origin_tags() {
	git ls-remote --tags origin 2>/dev/null | sed -n 's|.*refs/tags/\([^^]*\)$|\1|p' || true
}

# judge <features-file> [<allowlist-file>]: the claim guard with the two
# overrides. Returns the guard's exit code and never aborts the caller.
judge() {
	if [[ -n "${2:-}" ]]; then
		if CLAIMS_FEATURES_FILE="$1" CLAIMS_TAG_ALLOWLIST="$2" ./scripts/check-features-claims.sh; then
			return 0
		fi
	elif CLAIMS_FEATURES_FILE="$1" ./scripts/check-features-claims.sh; then
		return 0
	fi
	return 1
}

# agents_claims <sha> <claims-file>: append one "Shipped through <name>
# **vX.Y.Z**" line per "<name> vX.Y.Z" pair of the commit's AGENTS.md
# "Latest per module:" sentence. AGENTS.md carries other version mentions
# by design (history); only that sentence is version-truth.
# agents_claims_lines <label>: read the 'Latest per module' sentence on
# stdin, write one "Shipped through <name> **vX.Y.Z**" line per pair.
# agents_claims feeds it the commit's AGENTS.md; the self-test feeds it
# sentences of its own.
agents_claims_lines() {
	local pair line claims=0 sentence lines=()
	sentence="$(sed -n 's/.*Latest per module: //p' | head -n1)"
	[[ -n "$sentence" ]] || return 0
	sentence="${sentence%%)*}"
	while IFS= read -r pair; do
		# A pair of another shape is a format drift, not a claim to skip: a
		# skipped pair would be a claim nobody judges.
		if [[ ! "$pair" =~ ^[a-z]+\ v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
			echo "FAIL: $1 AGENTS.md 'Latest per module' carries a pair that is not '<name> vX.Y.Z': '$pair' (claim format drift?)" >&2
			return 1
		fi
		lines+=("Shipped through ${pair%% *} **${pair##* }**")
		claims=$((claims + 1))
	done < <(printf '%s\n' "${sentence%.}" | sed 's/, /\n/g')
	if ((claims == 0)); then
		echo "FAIL: $1 AGENTS.md 'Latest per module' sentence names no module version" >&2
		return 1
	fi
	for line in "${lines[@]}"; do
		echo "$line"
	done
	echo "claims read: $claims from AGENTS.md 'Latest per module'" >&2
}

agents_claims() {
	# No AGENTS.md is older history (NOTE); a sentence that is there and
	# unusable is a FAIL.
	if ! git cat-file -e "$1:AGENTS.md" 2>/dev/null; then
		echo "NOTE: ${1:0:12} carries no AGENTS.md: only FEATURES.md is judged" >&2
		return 0
	fi
	git show "$1:AGENTS.md" | agents_claims_lines "${1:0:12}"
}

if [[ "$mode" == run ]]; then
	if ! git show "$master_sha:FEATURES.md" >"$scratch/FEATURES.md" 2>"$scratch/show.err"; then
		echo "FAIL: ${master_sha:0:12} carries no FEATURES.md (not a commit of this repository, or the file is gone): $(tr '\n' ' ' <"$scratch/show.err")"
		exit 1
	fi
	agents_claims "$master_sha" >>"$scratch/FEATURES.md" 2>/dev/null

	on_origin="$(origin_tags)"
	allowlist=""
	if [[ -n "$on_origin" ]]; then
		{
			printf '%s\n' "$on_origin"
			printf '%s\n' ${tags[@]+"${tags[@]}"}
		} | sort -u >"$scratch/visible.txt"
		allowlist="$scratch/visible.txt"
	else
		echo "NOTE: origin unreachable: the allowlist leg is skipped and every local tag counts"
	fi

	if judge "$scratch/FEATURES.md" "$allowlist"; then
		echo "CLAIMS BEFORE PUSH: green for ${master_sha:0:12} (${#tags[@]} tag(s) in this push)"
		exit 0
	fi
	echo "FAIL: FEATURES.md or the 'Latest per module' sentence of AGENTS.md in ${master_sha:0:12} claims a module version whose tag is neither on origin nor in this push; push the tag with master (git push origin master <tag>), or push the tag first"
	exit 1
fi

# self_test proves both legs against the real repository, read-only: every
# claim of HEAD is backed by a tag on origin (green), and the first claim
# fails once its tag is missing from the allowlist (born-red, the incident).
self_test() {
	local on_origin version escaped
	on_origin="$(origin_tags)"
	if [[ -z "$on_origin" ]]; then
		echo "NOTE: origin unreachable: the self-test needs origin's tag list; skipped"
		return 0
	fi
	git show "HEAD:FEATURES.md" >"$scratch/FEATURES.md"
	agents_claims "HEAD" >>"$scratch/FEATURES.md" 2>/dev/null
	printf '%s\n' "$on_origin" | sort -u >"$scratch/origin.txt"
	if judge "$scratch/FEATURES.md" "$scratch/origin.txt" >"$scratch/leg1.log" 2>&1; then
		echo "self-test leg 1 (green, every claim backed by a tag on origin): OK"
	else
		echo "self-test leg 1 (green) FAILED:" >&2
		cat "$scratch/leg1.log" >&2
		return 1
	fi

	# The first claim's version, read with the claim guard's own expression,
	# removed in both tag shapes (lifecycle: vX.Y.Z, satellite: <module>/vX.Y.Z).
	version="$(sed -n 's/^Shipped through [a-z]* \*\*v\([0-9][0-9.]*\)\*\*.*/\1/p' "$scratch/FEATURES.md" | head -n1)"
	escaped="${version//./\\.}"
	grep -v -E "(^|/)v${escaped}\$" "$scratch/origin.txt" >"$scratch/minus.txt" || true
	if judge "$scratch/FEATURES.md" "$scratch/minus.txt" >"$scratch/leg2.log" 2>&1; then
		echo "self-test leg 2 (born-red) FAILED: the claim passed without its tag" >&2
		return 1
	fi
	if grep -q '^FAIL: FEATURES claims' "$scratch/leg2.log"; then
		echo "self-test leg 2 (born-red, the first claim's tag removed from origin's list): OK"
	else
		echo "self-test leg 2 (born-red) FAILED for another reason:" >&2
		cat "$scratch/leg2.log" >&2
		return 1
	fi

	# The agent-notes surface on its own: FEATURES claims untouched, one
	# version of the 'Latest per module' sentence set to a tag that exists
	# nowhere. Without the sentence leg this judge would be green.
	git show "HEAD:FEATURES.md" >"$scratch/leg3.md"
	agents_claims "HEAD" >"$scratch/leg3.agents" 2>/dev/null
	if grep -c '^Shipped through' "$scratch/leg3.agents" | grep -qx '0'; then
		echo "self-test leg 3 (born-red) FAILED: no claim was read from the 'Latest per module' sentence" >&2
		return 1
	fi
	sed -E '0,/(\*\*)v[0-9][0-9.]+(\*\*)$/s//\1v0.0.0\2/' "$scratch/leg3.agents" >>"$scratch/leg3.md"
	if judge "$scratch/leg3.md" "$scratch/origin.txt" >"$scratch/leg3.log" 2>&1; then
		echo "self-test leg 3 (born-red, an agent-notes version set to v0.0.0) FAILED: the claim passed without its tag" >&2
		return 1
	fi
	if grep -q '^FAIL: FEATURES claims [a-z]* v0.0.0' "$scratch/leg3.log"; then
		echo "self-test leg 3 (born-red, one agent-notes version set to v0.0.0): OK"
	else
		echo "self-test leg 3 (born-red) FAILED for another reason:" >&2
		cat "$scratch/leg3.log" >&2
		return 1
	fi

	# The parser on its own: a sentence with a malformed pair, one with a
	# pre-release version, and one without any version are refused instead
	# of read as fewer claims.
	parser_leg() {
		local label="$1" sentence="$2"
		if printf '%s\n' "$sentence" | agents_claims_lines probe >"$scratch/leg4.out" 2>"$scratch/leg4.err"; then
			echo "self-test leg 4 (born-red, $label) FAILED: the sentence passed" >&2
			return 1
		fi
		if grep -q '^FAIL: probe' "$scratch/leg4.err" && [[ ! -s "$scratch/leg4.out" ]]; then
			echo "self-test leg 4 (born-red, $label): OK"
		else
			cat "$scratch/leg4.err" "$scratch/leg4.out" >&2
			return 1
		fi
	}
	parser_leg "a pair that is not <name> vX.Y.Z" "Latest per module: lifecycle v0.14.0, cqrs soon" &&
		parser_leg "a pre-release version" "Latest per module: lifecycle v0.14.0, cqrs v0.11.0-rc.1" &&
		parser_leg "a sentence without a version" "Latest per module: see the module table" || return 1
}

self_test
echo "CLAIMS BEFORE PUSH SELF-TEST: all legs behave"
