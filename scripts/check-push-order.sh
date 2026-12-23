#!/usr/bin/env bash
# Push-order guard (2026-12-03 incident). master carried an integration/go.mod
# that pinned cqrs/v0.11.0 while that tag existed only in one checkout. Four
# manual pushes later, three CI runs had failed on `unknown revision
# cqrs/v0.11.0`, because integration resolves PUBLISHED tags only (its pin
# charter, integration/doc.go). A pin that reaches origin before its tag is
# red CI by construction, so the order is a guard:
#
#   Every go-appkit family tag pinned by integration/go.mod at the COMMIT
#   being pushed must be on origin, or leave before or with master.
#
#   ./scripts/check-push-order.sh <commit> [<tag>...]
#
# <commit> is the master tip about to be pushed (a push of any other branch
# is not checked: only master runs CI). <tag>... are the tags pushed with it
# (bare names or refs/tags/<name>). A pinned tag that exists nowhere is a FAIL
# as well (a pin to nothing). Offline (ls-remote fails) the guard degrades to
# a NOTE and passes: a push needs the network anyway, and an unreachable
# origin is its own loud error.
#
# Venues: .githooks/pre-push (leg 2), scripts/tag-module.sh.
#   ./scripts/check-push-order.sh --self-test   # born-red proof in a scratch clone
#
# Exit codes: 0 green · 1 a pinned tag would arrive after its pin · 2 usage.

# shellcheck shell=bash

set -euo pipefail

usage() {
	echo "usage: $0 <commit> [<tag>...] | --self-test"
}

self_test=0
case "${1:-}" in
"")
	usage >&2
	exit 2
	;;
--self-test) self_test=1 ;;
-h | --help)
	usage
	exit 0
	;;
-*)
	usage >&2
	exit 2
	;;
esac

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

# origin_tags: newline-separated tag names known to origin; empty = offline.
origin_tags="$(git ls-remote --tags origin 2>/dev/null | sed -n 's|.*[[:space:]]refs/tags/\([^^]*\)$|\1|p' || true)"
on_origin() { grep -qxF -- "$1" <<<"$origin_tags"; }

# pinned_tags <commit>: the go-appkit family tags that the commit's
# integration/go.mod requires DIRECTLY, one per line (lifecycle: v0.13.1, a
# satellite: cqrs/v0.11.0). An indirect require carries a trailing comment and
# does not match, so it can never hold a release hostage.
pinned_tags() {
	git show "$1:integration/go.mod" 2>/dev/null |
		sed -n -e 's@^[[:space:]]*github.com/larsartmann/go-appkit\(/[^ ]*\)\{0,1\}[[:space:]]\{1,\}\(v[0-9][0-9.]*\)[[:space:]]*$@\1/\2@p' |
		sed -e 's@^/@@'
}

judge() { # judge <commit> [<tag>...] ; prints one verdict, returns 1 on a red
	local commit="$1"
	shift
	local tags tag pushed in_push
	local missing=()
	tags="$(pinned_tags "$commit")"
	if [[ -z "$tags" ]]; then
		echo "FAIL: no go-appkit family pin parsed from integration/go.mod at $commit (module layout changed? teach pinned_tags in $0)"
		return 1
	fi
	while IFS= read -r tag; do
		if on_origin "$tag"; then
			continue
		fi
		if ! git cat-file -e "refs/tags/$tag" 2>/dev/null; then
			missing+=("$tag does not exist: integration/go.mod pins a tag that was never created")
			continue
		fi
		in_push=false
		for pushed in "$@"; do
			pushed="${pushed#refs/tags/}"
			if [[ "$pushed" == "$tag" ]]; then in_push=true; fi
		done
		if [[ "$in_push" == true ]]; then
			continue
		fi
		missing+=("$tag is LOCAL-ONLY: push it first (git push origin $tag), then master after the proxy serves it")
	done <<<"$tags"
	if ((${#missing[@]} > 0)); then
		echo "FAIL: pushing $commit would publish an integration pin ahead of its tag:"
		printf '  %s\n' "${missing[@]}"
		return 1
	fi
	echo "OK:   every go-appkit pin at $commit is on origin or in this push ($(wc -l <<<"$tags") pin(s))"
}

if ((self_test)); then
	scratch="$(mktemp -d /tmp/go-appkit-push-order-XXXXXX)"
	trap 'rm -rf "$scratch"' EXIT
	# A scratch origin that this test controls, then a clone of it: the
	# verdicts below never depend on which tags the source checkout carries.
	git clone --quiet --shared --bare "$root" "$scratch/origin.git" >&2
	git clone --quiet --shared "$scratch/origin.git" "$scratch/repo" >&2
	repo="$scratch/repo"
	guard="$repo/scripts/push-order-guard.sh"
	cp "$0" "$guard"
	git -C "$repo" switch --quiet -c selftest
	ident=(-c user.name=self-test -c user.email=self-test@example.invalid -c commit.gpgSign=false -c tag.gpgSign=false)

	# Fixture versions no real release will ever carry. The lifecycle pin is the
	# empty-sub-path shape that the first version of pinned_tags read wrong.
	published_core=v0.0.42424242
	published_cqrs=v0.0.42424243
	absent=v0.0.42424244
	never=v0.0.42424245

	pin_fixture() { # pin_fixture <lifecycle-version> <cqrs-version>
		cat >"$repo/integration/go.mod" <<EOF
module github.com/larsartmann/go-appkit/integration

go 1.27.4

require (
	github.com/larsartmann/go-appkit $1
	github.com/larsartmann/go-appkit/cqrs $2
	github.com/larsartmann/go-appkit/otel $never // indirect
	github.com/larsartmann/go-cqrs-lite/catalog/v4 v4.16.1
)
EOF
		git -C "$repo" "${ident[@]}" commit --quiet -am "self-test: pin lifecycle $1 and cqrs $2"
	}

	verdict() { # verdict <label> <want-exit> <needle or empty> <guard args...>
		local label="$1" want="$2" needle="$3" got out
		shift 3
		if out="$(bash "$guard" "$@" 2>&1)"; then got=0; else got=$?; fi
		if [[ "$got" != "$want" ]]; then
			echo "self-test FAIL: $label: expected exit $want, got $got" >&2
			printf '%s\n' "$out" >&2
			return 1
		fi
		if [[ -n "$needle" ]] && ! grep -qF -- "$needle" <<<"$out"; then
			echo "self-test FAIL: $label: the verdict does not name '$needle'" >&2
			printf '%s\n' "$out" >&2
			return 1
		fi
		echo "self-test ok: $label (exit $got)"
	}

	for tag in "$published_core" "cqrs/$published_cqrs"; do
		git -C "$repo" "${ident[@]}" tag "$tag" HEAD
		git -C "$repo" push --quiet origin "refs/tags/$tag"
	done
	pin_fixture "$published_core" "$published_cqrs"
	verdict "a lifecycle and a satellite pin, both on origin" 0 "2 pin(s)" HEAD

	pin_fixture "$absent" "$published_cqrs"
	verdict "a pin to a tag that exists nowhere" 1 "$absent does not exist" HEAD
	verdict "...still red when that tag is named in the push" 1 "$absent does not exist" HEAD "$absent"
	out="$(bash "$guard" HEAD 2>&1)" || true
	if grep -qF -- "$absent/" <<<"$out"; then
		echo "self-test FAIL: the lifecycle tag is read with a trailing slash" >&2
		printf '%s\n' "$out" >&2
		exit 1
	fi
	echo "self-test ok: the lifecycle pin carries no trailing slash"

	git -C "$repo" "${ident[@]}" tag "$absent" HEAD
	verdict "a pin to a local-only tag" 1 "$absent is LOCAL-ONLY" HEAD
	verdict "...green when it is pushed in the same command" 0 "2 pin(s)" HEAD "$absent"
	verdict "...green when a refs/tags/ name is passed" 0 "2 pin(s)" HEAD "refs/tags/$absent"

	git -C "$repo" push --quiet origin "refs/tags/$absent"
	verdict "...green once the tag is on origin" 0 "2 pin(s)" HEAD

	pin_fixture "$absent" "v0.0.42424246"
	verdict "a satellite pin to a tag that exists nowhere" 1 "cqrs/v0.0.42424246 does not exist" HEAD
	verdict "...still red when a bare lifecycle tag is named instead" 1 "cqrs/v0.0.42424246 does not exist" HEAD "$published_core"

	verdict "a commit that does not exist" 2 "is not a commit" 0000000
	verdict "no arguments" 2 "usage:"
	exit 0
fi

commit="$1"
shift
if ! git cat-file -e "${commit}^{commit}" 2>/dev/null; then
	echo "FAIL: $commit is not a commit in this repository"
	exit 2
fi

if [[ -z "$origin_tags" ]]; then
	echo "NOTE: origin unreachable (ls-remote failed): push-order leg skipped"
	exit 0
fi
judge "$commit" "$@"
