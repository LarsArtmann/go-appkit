#!/usr/bin/env bash
# Pin-drift guard (SUPERB plan v4 C1). Both 2026-09-17 drift incidents were
# findable by one grep and nothing ran it; this script is that grep, run
# permanently:
#
#   1. The AGENTS.md release line ("ON ORIGIN through **lifecycle vX.Y.Z**" or the
#      "Latest per module: lifecycle vX.Y.Z, ..." form) names a tag that actually
#      exists (catches: release shipped while AGENTS still named the previous
#      version).
#   1b. EVERY module's claim in the "Latest per module" list equals that
#      module's newest tag, and every tagged module is claimed (catches the
#      2026-10-06 class — family train shipped while AGENTS still said
#      "pending" — for all modules, not just the lifecycle module).
#   2. integration/go.mod pins the LATEST published tag of every go-appkit
#      family module it requires (catches: release train without the
#      integration pin bump — integration must always test exactly what a
#      fresh consumer resolves from the proxy).
#   2b. integration/go.mod pins go-cqrs-lite modules at tags PUBLISHED in
#      the separate LarsArtmann/go-cqrs-lite repository (one ls-remote
#      roundtrip; catches the 2026-12-03/04 class: a pin at a tag that
#      existed in one local checkout only, so every consumer build would
#      fail with "unknown revision" and nothing would say so). A newer
#      published tag of the same module is a loud NOTE, never a failure.
#      Offline rule: an empty go-cqrs-lite origin list degrades the check
#      to local tags of the pinned go-cqrs-lite module paths (loud NOTE);
#      when even that list is empty (the normal clean checkout) section
#      2b is skipped with a loud NOTE and a "check skipped (offline)"
#      summary. Offline never fails a pin.
#   3. Root go.mod and go.work declare the same go directive (catches: the
#      accidental go 1.27.1 directive bump that broke every local
#      workspace command on 2026-09-17).
#   4. The SigNoz dashboard artifact exists at its documented path and
#      parses as JSON (catches: rename/delete while README/FEATURES still
#      point at it).
#
# Release-window rule (2026-11-06, issue54 session §e1): "newest tag exists
# locally but not on origin" is the NORMAL state between `git tag -a` and
# `git push` (the pre-tag ritual runs this gate in exactly that window), so
# it is a loud NOTE, not drift. Only a claim/pin that matches NEITHER a
# local nor an origin tag is a failure; when origin is unreachable the
# origin leg degrades to local-only verification with its own loud line.
#
# CI runs this from a fetch-depth: 0 checkout (check 1 and 2 need full tag
# history). Locally it runs against the local clone in under a second:
#
#   ./scripts/check-pin-drift.sh
#
# --self-test exercises only the check 2b verdict logic on fixture pin and
# tag lists inside a scratch directory: no network, no git, no repository
# access. It prints "ok N" / "FAIL N" per case and exits non-zero on any
# FAIL.

set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

status=0
fail() {
	echo "FAIL: $*"
	status=1
}
ok() { echo "OK:   $*"; }
note() { echo "NOTE: $*"; }

# --- go-cqrs-lite pins (check 2b): pure verdict helpers ----------------------
# The go-cqrs-lite family lives in the SEPARATE public repository
# LarsArtmann/go-cqrs-lite and tags its modules "<path>/vX.Y.Z": module
# github.com/larsartmann/go-cqrs-lite/system/v4 at v4.13.0 is the tag
# system/v4.13.0 (the trailing /vN of the module path is the major version
# and is not repeated in the tag). Every function below takes its inputs as
# arguments so --self-test can inject fixtures without touching git.
semver_gt() {
	# semver_gt <a> <b>: true if semver a is strictly newer than b. Only the
	# core vX.Y.Z numbers count: the leading v and everything after "-" or
	# "+" are ignored, so a pre-release suffix never makes a tag newer.
	local a="${1#v}" b="${2#v}"
	local -a pa pb
	local i an bn
	a="${a%%-*}"
	a="${a%%+*}"
	b="${b%%-*}"
	b="${b%%+*}"
	IFS=. read -r -a pa <<<"$a"
	IFS=. read -r -a pb <<<"$b"
	for i in 0 1 2; do
		an="${pa[i]:-0}"
		an="${an//[!0-9]/}"
		an="${an:-0}"
		bn="${pb[i]:-0}"
		bn="${bn//[!0-9]/}"
		bn="${bn:-0}"
		if ((an > bn)); then
			return 0
		fi
		if ((an < bn)); then
			return 1
		fi
	done
	return 1
}

cqrs_newest_tag() {
	# cqrs_newest_tag <path> <published-tags>: prints the newest tag
	# "<path>/vX.Y.Z" of exactly that module from the newline-separated tag
	# list. Tags one level deeper ("<path>/sub/v1.0.0") belong to a
	# different nested module and are ignored. Ties on core numbers are won
	# by the bare release, not a pre-release or build variant.
	local path="$1" published="$2" tag ver core best="" best_core=""
	while IFS= read -r tag; do
		[[ -n "$tag" ]] || continue
		[[ "$tag" == "$path/"* ]] || continue
		ver="${tag#"$path"/}"
		if [[ "$ver" != v[0-9]* || "$ver" == */* ]]; then
			continue
		fi
		core="${ver#v}"
		core="${core%%-*}"
		core="${core%%+*}"
		if [[ -z "$best_core" ]] || semver_gt "$core" "$best_core"; then
			best="$tag"
			best_core="$core"
		elif [[ "$core" == "$best_core" && "$ver" != *-* && "$ver" != *+* ]]; then
			best="$tag"
			best_core="$core"
		fi
	done <<<"$published"
	printf '%s\n' "$best"
}

go_cqrs_lite_direct_pins() {
	# go_cqrs_lite_direct_pins <go-mod-path>: prints "<module-path> <version>"
	# for every DIRECT go-cqrs-lite require: every require () block line of
	# the form "<tab>github.com/larsartmann/go-cqrs-lite/<path> <version>"
	# without a trailing "// indirect". Single-line requires and exclude or
	# replace blocks are not pins and are not scanned.
	local go_mod="$1"
	awk '
		/^require \(/ {inreq = 1; next}
		/^\)/         {inreq = 0}
		inreq && $1 ~ /^github\.com\/larsartmann\/go-cqrs-lite\// && $0 !~ /\/\/ indirect/ {print $1 " " $2}
	' "$go_mod"
}

# go_cqrs_lite_local_tags <pins>: the offline fallback tag source. Prints
# every LOCAL tag of the form "<path>/vX.Y.Z" for one of the pinned module
# paths (the 2026-12-03/04 incident tags were imported into this checkout
# once, so local tags can still catch a nowhere-published pin offline).
# Tags of THIS repository's own family modules share the surface grammar
# (systemd/v0.2.0, cqrs/v1.0.0) but are not go-cqrs-lite tags; scoping to
# the pinned paths keeps the fallback list empty in the normal clean
# checkout, so an offline run skips section 2b instead of failing every
# pin against unrelated family tags.
go_cqrs_lite_local_tags() {
	local pins="$1" mod path pattern tag
	local out=""
	while read -r mod _; do
		[[ -n "$mod" ]] || continue
		path="${mod#github.com/larsartmann/go-cqrs-lite/}"
		path="${path%/v[0-9]*}" # the /vN major suffix is not part of the tag
		pattern="$path/v[0-9]*"
		while IFS= read -r tag; do
			[[ -n "$tag" ]] || continue
			out+="$tag"$'\n'
		done < <(git tag -l -- "$pattern")
	done <<<"$pins"
	printf '%s' "$out"
}

# check_go_cqrs_lite_pins <pins> <origin-tags> <local-tags>: one verdict
# line per direct go-cqrs-lite pin plus a summary line. <pins> is the
# go_cqrs_lite_direct_pins output; <origin-tags> is the parsed ls-remote
# tag list of LarsArtmann/go-cqrs-lite; <local-tags> is the offline
# fallback (local tags of the pinned go-cqrs-lite module paths). An empty
# origin list degrades the tag source to <local-tags> with a loud NOTE;
# when the fallback is empty too (the NORMAL clean checkout) the section
# is skipped with a second loud NOTE and a "check skipped (offline)"
# summary. Offline never fails a pin: published-nowhere FAILs only occur
# when a tag source exists (origin list, or non-empty local fallback).
check_go_cqrs_lite_pins() {
	local pins="$1" origin="$2" local_tags="$3" published=""
	local mod want path tag newest
	local n_pins=0 n_pub=0 n_newer=0 n_fail=0
	if [[ -n "$origin" ]]; then
		published="$origin"
	else
		# Offline. The degradation note prints exactly once, whether the
		# local fallback can judge the pins or the whole section skips.
		note "go-cqrs-lite origin unreachable, check 2b degraded to local-only verification"
		if [[ -z "$local_tags" ]]; then
			while read -r mod _; do
				[[ -n "$mod" ]] || continue
				n_pins=$((n_pins + 1))
			done <<<"$pins"
			note "check 2b skipped: no go-cqrs-lite tag source available"
			echo "go-cqrs-lite pins: $n_pins direct pin(s) found, check skipped (offline)"
			return 0
		fi
		published="$local_tags"
	fi
	while read -r mod want; do
		[[ -n "$mod" ]] || continue
		n_pins=$((n_pins + 1))
		path="${mod#github.com/larsartmann/go-cqrs-lite/}"
		path="${path%/v[0-9]*}" # the /vN major suffix is not part of the tag
		tag="$path/$want"
		if grep -qxF -- "$tag" <<<"$published"; then
			newest="$(cqrs_newest_tag "$path" "$published")"
			if [[ -n "$newest" ]] && semver_gt "${newest#"$path"/}" "$want"; then
				n_newer=$((n_newer + 1))
				note "go-cqrs-lite $path pinned at $want, newest published is $newest (upgrade available)"
			else
				n_pub=$((n_pub + 1))
				ok "go-cqrs-lite $path pinned at $want (published)"
			fi
		else
			n_fail=$((n_fail + 1))
			fail "integration/go.mod pins go-cqrs-lite $path $want, which is published nowhere (a fresh consumer cannot resolve it)"
		fi
	done <<<"$pins"
	echo "go-cqrs-lite pins: $n_pins direct pin(s) checked ($n_pub published, $n_newer with a newer tag, $n_fail unpublished)"
}

# self_test_go_cqrs_lite_pins: runs the check 2b verdict logic on fixtures.
# No network, no git, no repository access: pin and tag lists are injected
# as arguments, the one file fixture (a go.mod excerpt) lives in a scratch
# directory that this function creates and cleans up itself. Prints "ok N"
# or "FAIL N" per case and returns non-zero if any case fails.
self_test_go_cqrs_lite_pins() {
	# scratch must stay visible to the EXIT trap after this function
	# returns, so it is deliberately a global, not a local.
	local cases=0 cases_failed=0 failures_in_case=0 case_detail=""
	local pins="" origin_fixture="" local_fixture="" out=""
	scratch="$(mktemp -d)"

	# shellcheck disable=SC2329
	cleanup_self_test() {
		rm -rf -- "$scratch"
	}
	trap cleanup_self_test EXIT

	# Case helpers. Capturing the verdict output into "out" also isolates
	# the production fail() status bump inside the command substitution
	# subshell, so fixture FAILs never flip the script's exit status.
	expect() {
		if ! grep -qF -- "$2" <<<"$1"; then
			failures_in_case=$((failures_in_case + 1))
			case_detail+="      missing: $2"$'\n'
		fi
	}
	reject() {
		if grep -qF -- "$2" <<<"$1"; then
			failures_in_case=$((failures_in_case + 1))
			case_detail+="      unexpected: $2"$'\n'
		fi
	}
	finish_case() {
		cases=$((cases + 1))
		if ((failures_in_case == 0)); then
			echo "ok $cases $1"
		else
			echo "FAIL $cases $1"
			printf '%s' "$case_detail"
			cases_failed=$((cases_failed + 1))
		fi
		failures_in_case=0
		case_detail=""
	}

	# 1) published pin OK
	pins="github.com/larsartmann/go-cqrs-lite/system v4.13.0"
	origin_fixture=$'system/v4.12.0\nsystem/v4.13.0'
	out="$(check_go_cqrs_lite_pins "$pins" "$origin_fixture" "")"
	expect "$out" "OK:   go-cqrs-lite system pinned at v4.13.0 (published)"
	expect "$out" "go-cqrs-lite pins: 1 direct pin(s) checked (1 published, 0 with a newer tag, 0 unpublished)"
	reject "$out" "NOTE: "
	reject "$out" "FAIL: "
	finish_case "published pin OK"

	# 2) unpublished pin FAIL
	pins="github.com/larsartmann/go-cqrs-lite/ghost v9.9.9"
	origin_fixture="ghost/v9.8.0"
	out="$(check_go_cqrs_lite_pins "$pins" "$origin_fixture" "")"
	expect "$out" "FAIL: integration/go.mod pins go-cqrs-lite ghost v9.9.9, which is published nowhere (a fresh consumer cannot resolve it)"
	expect "$out" "go-cqrs-lite pins: 1 direct pin(s) checked (0 published, 0 with a newer tag, 1 unpublished)"
	reject "$out" "OK:   "
	reject "$out" "NOTE: "
	finish_case "unpublished pin FAIL"

	# 3) newer tag NOTE (upgrade available, never a failure)
	pins="github.com/larsartmann/go-cqrs-lite/system v4.13.0"
	origin_fixture=$'system/v4.13.0\nsystem/v4.14.0'
	out="$(check_go_cqrs_lite_pins "$pins" "$origin_fixture" "")"
	expect "$out" "NOTE: go-cqrs-lite system pinned at v4.13.0, newest published is system/v4.14.0 (upgrade available)"
	expect "$out" "go-cqrs-lite pins: 1 direct pin(s) checked (0 published, 1 with a newer tag, 0 unpublished)"
	reject "$out" "OK:   "
	reject "$out" "FAIL: "
	finish_case "newer tag NOTE"

	# 4) pre-release suffix not newer (same core numbers: no NOTE)
	pins="github.com/larsartmann/go-cqrs-lite/system v4.14.0"
	origin_fixture=$'system/v4.14.0-rc1\nsystem/v4.14.0+meta\nsystem/v4.14.0'
	out="$(check_go_cqrs_lite_pins "$pins" "$origin_fixture" "")"
	expect "$out" "OK:   go-cqrs-lite system pinned at v4.14.0 (published)"
	reject "$out" "NOTE: "
	reject "$out" "FAIL: "
	finish_case "pre-release suffix not newer"

	# 5) indirect requires ignored (pin-file parser on a fixture go.mod)
	cat >"$scratch/go.mod" <<'EOF'
module example.com/integration

go 1.27.2

require (
	github.com/larsartmann/go-cqrs-lite/system v4.13.0
	github.com/larsartmann/go-cqrs-lite/cmd v1.2.3 // indirect
	github.com/larsartmann/go-appkit/core v1.0.0
)
EOF
	pins="$(go_cqrs_lite_direct_pins "$scratch/go.mod")"
	expect "$pins" "github.com/larsartmann/go-cqrs-lite/system v4.13.0"
	reject "$pins" "go-cqrs-lite/cmd"
	reject "$pins" "go-appkit"
	finish_case "indirect requires ignored"

	# 6) offline fallback: empty origin list, local list used
	pins="github.com/larsartmann/go-cqrs-lite/system v4.13.0"
	local_fixture=$'system/v4.13.0\nsystem/v4.12.0'
	out="$(check_go_cqrs_lite_pins "$pins" "" "$local_fixture")"
	expect "$out" "NOTE: go-cqrs-lite origin unreachable, check 2b degraded to local-only verification"
	expect "$out" "OK:   go-cqrs-lite system pinned at v4.13.0 (published)"
	reject "$out" "FAIL: "
	finish_case "offline fallback to the local tag list"

	# 7) offline AND empty local fallback (the NORMAL clean checkout):
	#    skip the section entirely, no per-pin verdict, never a failure
	pins=$'github.com/larsartmann/go-cqrs-lite/system v4.13.0\ngithub.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6'
	out="$(check_go_cqrs_lite_pins "$pins" "" "")"
	expect "$out" "NOTE: go-cqrs-lite origin unreachable, check 2b degraded to local-only verification"
	expect "$out" "NOTE: check 2b skipped: no go-cqrs-lite tag source available"
	expect "$out" "go-cqrs-lite pins: 2 direct pin(s) found, check skipped (offline)"
	reject "$out" "OK:   "
	reject "$out" "FAIL: "
	finish_case "offline with empty local list skips without failing any pin"

	if ((cases_failed > 0)); then
		printf 'self-test: %d of %d case(s) failed\n' "$cases_failed" "$cases"
		return 1
	fi
	printf 'self-test: all %d case(s) ok\n' "$cases"
	return 0
}

# --self-test: fixtures only. Must run before any network or git access.
if [[ "${1:-}" == "--self-test" ]]; then
	if self_test_go_cqrs_lite_pins; then
		exit 0
	else
		exit 1
	fi
fi

# --- origin tag state (one roundtrip) ----------------------------------------
# origin_tags: newline-separated tag names known to origin. Empty means the
# ls-remote failed (offline); the origin leg then DEGRADES to local-only
# verification with a loud line instead of failing every claim.
origin_tags="$(git ls-remote --tags origin 2>/dev/null | sed -n 's|.*refs/tags/\([^^]*\)$|\1|p' || true)"
origin_reachable=1
if [[ -z "$origin_tags" ]]; then
	note "origin unreachable (ls-remote failed) — release-window check degraded to local-only verification"
	origin_reachable=0
fi

tag_on_origin() {
	local tag="$1"
	[[ "$origin_reachable" == 1 ]] || return 1
	grep -qxF "$tag" <<<"$origin_tags"
}

# tag_state <full-tag-name>: prints "origin" | "local-only" | "absent".
tag_state() {
	local tag="$1"
	if git cat-file -e "${tag}^{commit}" 2>/dev/null; then
		if tag_on_origin "$tag"; then
			echo origin
		else
			echo local-only
		fi
	else
		echo absent
	fi
}

# 1) AGENTS release line vs git tags.
core_version="$(sed -n 's/.*ON ORIGIN through \*\*\(core\|lifecycle\) \(v[0-9][0-9.]*\)\*\*.*/\2/p' AGENTS.md | head -n1)"
if [[ -z "$core_version" ]]; then
	core_version="$(sed -n 's/.*Latest per module: \(core\|lifecycle\) \(v[0-9][0-9.]*\),.*/\2/p' AGENTS.md | head -n1)"
fi
if [[ -z "$core_version" ]]; then
	fail "AGENTS.md has no 'ON ORIGIN through **lifecycle vX.Y.Z**' or 'Latest per module: lifecycle vX.Y.Z' release line"
elif git tag -l -- "$core_version" | grep -qxF "$core_version"; then
	state="$(tag_state "$core_version")"
	case "$state" in
	origin) ok "AGENTS release line $core_version exists as a tag on origin" ;;
	local-only)
		ok "AGENTS release line $core_version exists locally"
		note "$core_version is LOCAL-ONLY (not yet on origin) — release window: push before consumers can resolve it"
		;;
	absent) fail "AGENTS release line names $core_version but the tag is in an unreachable state" ;;
	esac
else
	fail "AGENTS release line says $core_version but git tag -l has no such tag"
fi

# 1b) Per-module claims: every "name vX.Y.Z" in the "Latest per module" list
#     must equal that module's newest tag, and every tagged module must be
#     claimed. Catches the 2026-10-06 class (family train shipped while
#     AGENTS still said "pending") for EVERY module, mechanically — the
#     same-train release-state rule (Release Ritual step 3) as code.
tag_pattern() {
	case "$1" in
	core | lifecycle) echo "v*" ;;
	cqrs | otel | flightrecorder | health | realtime | docs | errorpages | security | systemd | config | preset | httpx | appshell) echo "$1/v*" ;;
	frh) echo "flightrecorderhealth/v*" ;;
	*) return 1 ;;
	esac
}

latest_line="$(sed -n 's/.*Latest per module: //p' AGENTS.md | head -n1)"
if [[ -z "$latest_line" ]]; then
	fail "AGENTS.md has no 'Latest per module: ...' line (per-module claims unparseable)"
else
	# The list ends the parenthetical release sentence; cut at the last ')'.
	claims="${latest_line%%).*}"
	# STRICT parser (2026-11-06 rewrite, issue54 §e3): every entry must be
	# exactly "name vX.Y.Z" — the old aggregate-count check ("15 entries but
	# 12 parse") never named the corrupting token, so prose inside the list
	# silently corrupted the claim set. Name every offender.
	pairs=""
	offenders=""
	while IFS= read -r entry; do
		entry="$(printf '%s' "$entry" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')"
		[[ -n "$entry" ]] || continue
		if [[ "$entry" =~ ^[a-z]+[[:space:]]+v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
			pairs+="$entry"$'\n'
		else
			offenders+="  '$entry' (expected 'name vX.Y.Z')"$'\n'
		fi
	done < <(printf '%s\n' "$claims" | tr ',' '\n')
	if [[ -n "$offenders" ]]; then
		fail "Latest-per-module line carries unparseable entries (strict list):"
		printf '%s' "$offenders"
	fi
	declare -A claimed=()
	while read -r name version; do
		[[ -n "$name" ]] || continue
		if ! pattern="$(tag_pattern "$name")"; then
			fail "unknown module short name '$name' in the Latest-per-module line (extend tag_pattern in check-pin-drift.sh)"
			continue
		fi
		claimed["$name"]=1
		tag_latest="$(git tag -l -- "$pattern" | sort -V | tail -n1)"
		tag_version="${tag_latest#*/}"
		if [[ -z "$tag_latest" ]]; then
			fail "$name: AGENTS claims $version but no tags match $pattern (claim ahead of a tag that does not exist)"
		elif [[ "$version" != "$tag_version" ]]; then
			fail "$name: AGENTS claims $version but the newest tag is $tag_latest (same-train release-state update missed?)"
		else
			state="$(tag_state "$tag_latest")"
			case "$state" in
			origin) ok "$name claim $version == newest tag $tag_latest (on origin)" ;;
			local-only)
				ok "$name claim $version == newest tag $tag_latest (local)"
				note "$tag_latest is LOCAL-ONLY (not yet on origin) — release window: push before consumers can resolve it"
				;;
			absent) fail "$name: claim $version verified against $tag_latest which is in an unreachable state" ;;
			esac
		fi
	done <<<"$pairs"

	# Reverse: every TAGGED module must appear in the claims (module set from
	# go.work use entries — the charter guard keeps that list honest).
	while read -r use_entry; do
		case "$use_entry" in
		".") dir_name="lifecycle" ;;
		./integration) continue ;;
		.*) dir_name="${use_entry#./}" ;;
		*) continue ;;
		esac
		short="$dir_name"
		[[ "$dir_name" == "flightrecorderhealth" ]] && short="frh"
		if ! pattern="$(tag_pattern "$short" 2>/dev/null)"; then
			fail "go.work member $use_entry is missing from the pin-guard module map (extend tag_pattern)"
			continue
		fi
		tag_latest="$(git tag -l -- "$pattern" | sort -V | tail -n1)"
		if [[ -n "$tag_latest" && -z "${claimed[$short]:-}" ]]; then
			fail "$dir_name has tags (newest $tag_latest) but is not claimed in the Latest-per-module line"
		fi
	done < <(awk '/^use \(/{f=1; next} /^\)/{f=0} f && NF {print $1}' go.work)
fi

# 2) integration pins == latest published family tag.
go_mod="integration/go.mod"
if [[ ! -f "$go_mod" ]]; then
	fail "$go_mod missing"
	exit 1
fi
pins="$(awk '/^require \(/,/^\)/' "$go_mod" | awk '$1 ~ /^github\.com\/larsartmann\/go-appkit/ && $0 !~ /\/\/ indirect/ {print $1 " " $2}')"
if [[ -z "$pins" ]]; then
	fail "no direct go-appkit family requires found in $go_mod"
fi
while read -r mod want; do
	[[ -n "$mod" ]] || continue
	sub="${mod#github.com/larsartmann/go-appkit}"
	sub="${sub#/}"
	if [[ -z "$sub" ]]; then
		pattern="v*"
	else
		pattern="$sub/v*"
	fi
	latest="$(git tag -l -- "$pattern" | sort -V | tail -n1)"
	if [[ -z "$latest" ]]; then
		fail "$mod: no tags matching $pattern"
	else
		latest_version="${latest#"$sub/"}"
		if [[ "$want" == "$latest_version" ]]; then
			state="$(tag_state "$latest")"
			case "$state" in
			origin) ok "$mod pinned at latest published tag $latest (on origin)" ;;
			local-only)
				ok "$mod pinned at latest tag $latest (local)"
				note "$latest is LOCAL-ONLY (not yet on origin) — release window: the pin resolves from the proxy only after push"
				;;
			absent) fail "$mod: pin verified against $latest which is in an unreachable state" ;;
			esac
		else
			fail "$mod pinned at $want but latest published tag is $latest (release train shipped without the integration pin bump?)"
		fi
	fi
done <<<"$pins"

# 2b) go-cqrs-lite pins: integration/go.mod pins PUBLISHED tags of the
#     go-cqrs-lite family (separate LarsArtmann/go-cqrs-lite repository,
#     tag grammar "<path>/vX.Y.Z"). On 2026-12-03/04 a session worked with
#     go-cqrs-lite tags that existed in one local checkout only; a pin at
#     such a tag would have broken every consumer build with "unknown
#     revision" and nothing would have said so. One ls-remote roundtrip
#     against the public repo gives the published list. Verdict per direct
#     pin: tag published = OK, newer published tag of the same module = a
#     loud NOTE (upgrade available, never a failure), tag published
#     nowhere = FAIL. Offline rule: an empty origin list degrades to
#     local tags of the pinned go-cqrs-lite module paths with a loud
#     NOTE; when even that list is empty (the normal clean checkout)
#     the section is skipped with a loud NOTE and a "check skipped
#     (offline)" summary. Offline never fails a pin.
cqrs_pins="$(go_cqrs_lite_direct_pins "$go_mod")"
if [[ -z "$cqrs_pins" ]]; then
	fail "no direct go-cqrs-lite requires found in $go_mod"
fi
cqrs_origin_tags="$(git ls-remote --tags https://github.com/LarsArtmann/go-cqrs-lite.git 2>/dev/null | sed -n 's|.*refs/tags/\([^^]*\)$|\1|p' || true)"
cqrs_local_tags=""
if [[ -z "$cqrs_origin_tags" ]]; then
	# Offline fallback: ONLY local tags of the pinned go-cqrs-lite module
	# paths count as a tag source. This repository's own family tags
	# (systemd/v0.2.0, cqrs/v1.0.0) share the surface grammar but are
	# not go-cqrs-lite tags; counting them would make the normal clean
	# checkout look like it has a tag source and fail every pin
	# offline. An empty fallback list skips the section entirely.
	cqrs_local_tags="$(go_cqrs_lite_local_tags "$cqrs_pins")"
fi
check_go_cqrs_lite_pins "$cqrs_pins" "$cqrs_origin_tags" "$cqrs_local_tags"

# 2c) Cross-repo contract pins (cqrs-htmx, go-sse, ssetest, httputil) ==
#     newest PUBLISHED version. The 2026-09-28 audit found cqrs-htmx pinned
#     at v4.9.0 while v4.12.0 was latest — nothing guarded cross-repo pins,
#     so integration was NOT testing what a fresh consumer resolves. These
#     live in other repos, so the newest version comes from the module proxy
#     (needs network; CI and dev machines have it).
#
#     held_pins: DELIBERATE holds, not drift — a recorded decision with an
#     unblock trigger. Green only while the pin is EXACTLY the held version:
#     bumping the pin without removing the hold (or vice versa) goes red, so
#     two can never drift apart silently. EMPTY since 2026-11-28: the
#     2026-11-06 hold on cqrs-htmx + go-sse (go-sse v0.7.0 pulls a-h/templ
#     v0.3.1100, whose removed templ.ResolveAttributeValue broke generated
#     code in templ-components <= v1.26.0 and catalog <= v4.12.0) met its
#     recorded unblock trigger (catalog v4.15.1 is migrated) and the pair
#     bumped together with templ-components. Quote module-path keys when a
#     new hold is recorded: shfmt reads an unquoted subscript as arithmetic.
declare -A held_pins=()
for mod in github.com/larsartmann/cqrs-htmx/v4 github.com/larsartmann/go-sse github.com/larsartmann/go-sse/ssetest github.com/larsartmann/httputil; do
	want="$(awk '/^require \(/,/^\)/' "$go_mod" | awk -v m="$mod" '$1 == m && $0 !~ /\/\/ indirect/ {print $2}')"
	if [[ -z "$want" ]]; then
		fail "$go_mod has no direct require for $mod"
		continue
	fi
	# Self-pin the toolchain: derive the floor from this tree's root go.mod
	# (train-proof — the 2026-10-12 1.27.2 train made the hard-coded go1.27.1
	# prefix fail silently: cqrs-htmx v4.14.0 requires >= 1.27.2, `go list`
	# died with "requires go >= 1.27.2", swallowed by 2>/dev/null, and every
	# cross-repo leg reported "could not query"). An ambient GOTOOLCHAIN=local
	# on the 1.26.7 machine default kills `go list` the same way.
	repo_floor="$(sed -n 's/^go //p' go.mod | head -n1)"
	# shellcheck source-path=SCRIPTDIR/lib
	# shellcheck source=toolchain.sh
	# shellcheck disable=SC1091
	source "$(cd "$(dirname "$0")" && pwd)/lib/toolchain.sh"
	latest="$(GOWORK=off GOTOOLCHAIN="$(go_toolchain_for "$repo_floor")" go list -m -versions "$mod" 2>/dev/null | tr ' ' '\n' | grep -E '^v[0-9]+\.[0-9]+' | sort -V | tail -n1 || true)"
	if [[ -z "$latest" ]]; then
		fail "$mod: could not query the module proxy for published versions"
	elif [[ "$want" == "$latest" ]]; then
		ok "$mod pinned at latest published version $latest"
	elif [[ "${held_pins[$mod]:-}" == "$want" ]]; then
		ok "$mod HELD at $want (recorded decision; latest $latest — see held_pins comment)"
	elif [[ -n "${held_pins[$mod]:-}" ]]; then
		fail "$mod pinned at $want but the recorded hold is ${held_pins[$mod]} (pin and hold drifted apart — update both in one change)"
	else
		fail "$mod pinned at $want but latest published version is $latest (bump integration/go.mod + the documentedPins fixture together)"
	fi
done

# 3) root go.mod vs go.work go directive. 2026-11-23 floor policy: the
#    published floor is the root go.mod; go.work rides the MAX member
#    directive (Go rejects a lower workspace line, measured 2026-11-23), so
#    the rule is go.work >= root go.mod — equality OR above both pass.
gomod_go="$(awk '$1 == "go" { print $2; exit }' go.mod 2>/dev/null || true)"
gowork_go="$(awk '$1 == "go" { print $2; exit }' go.work 2>/dev/null || true)"
if [[ -z "$gomod_go" || -z "$gowork_go" ]]; then
	fail "could not read the go directive from go.mod/go.work"
elif [[ "$(printf '%s\n%s\n' "$gomod_go" "$gowork_go" | sort -V | head -1)" == "$gomod_go" ]]; then
	ok "go.work go $gowork_go >= published floor go $gomod_go (root go.mod; go.work rides the max member directive)"
else
	fail "go.work says go $gowork_go but the published floor (root go.mod) is go $gomod_go — go.work must be >= every member directive (Go rejects a lower workspace line)"
fi

# 4) The SigNoz dashboard artifact exists at its documented path and parses
#    as JSON. The README, dashboards/README, FEATURES, and the deep-dive
#    report all name otel/dashboards/appkit-http-dashboard.json — a rename
#    or deletion must fail loudly here, not break a documented import
#    instructions trail.
dashboard="otel/dashboards/appkit-http-dashboard.json"
if [[ ! -f "$dashboard" ]]; then
	fail "SigNoz dashboard artifact missing at $dashboard (rename recorded in README/dashboards/README/FEATURES?)"
elif ! jq -e '. != null' "$dashboard" >/dev/null 2>&1; then
	fail "$dashboard does not parse as JSON"
else
	schema="$(jq -r '.schemaVersion // "missing"' "$dashboard" 2>/dev/null)"
	ok "SigNoz dashboard artifact $dashboard present, JSON-valid (schemaVersion: $schema)"
fi

exit "$status"
