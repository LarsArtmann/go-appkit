#!/usr/bin/env bash
# Push-order guard (2026-12-03 incident). master carried an integration/go.mod
# that pinned cqrs/v0.11.0 while that tag existed only in one checkout. Four
# manual pushes later, three CI runs had failed on `unknown revision
# cqrs/v0.11.0`, because integration resolves PUBLISHED tags only (its pin
# charter, integration/doc.go). A pin that reaches origin before its tag is
# red CI by construction, so the order is a guard:
#
#   Every go-appkit family tag pinned by integration/go.mod at the COMMIT
#   being pushed must be on origin, or be pushed in the same command.
#
#   ./scripts/check-push-order.sh <commit> [<tag>...]
#
# <commit> is the master tip about to be pushed (a push of any other branch
# is not checked: only master runs CI). <tag>... are the tags pushed with it.
# A pinned tag that exists nowhere is a FAIL as well (a pin to nothing).
# Offline (ls-remote fails) the guard degrades to a NOTE and passes: a push
# needs the network anyway, and an unreachable origin is its own loud error.
#
# Venues: .githooks/pre-push (leg 2), scripts/tag-module.sh.
#   ./scripts/check-push-order.sh --self-test   # born-red proof in a scratch clone
#
# Exit codes: 0 green · 1 a pinned tag would arrive after its pin · 2 usage.

set -euo pipefail

usage() {
	echo "usage: $0 <commit> [<tag>...] | --self-test"
}

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

# origin_tags: newline-separated tag names known to origin; empty = offline.
origin_tags="$(git ls-remote --tags origin 2>/dev/null | sed -n 's|.*[[:space:]]refs/tags/\([^^]*\)$|\1|p' || true)"
on_origin() { grep -qxF "$1" <<<"$origin_tags"; }

# pins <commit>: "<module-sub-path> <version>" per direct go-appkit family
# require in that commit's integration/go.mod (sub-path empty for core).
pins() {
	git show "$1:integration/go.mod" 2>/dev/null |
		sed -n 's@^[[:space:]]*github.com/larsartmann/go-appkit\([^ ]*\)[[:space:]]\+\(v[0-9][0-9.]*\)[[:space:]]*$@\1 \2@p'
}

judge() { # judge <commit> <tag>... ; prints verdicts, returns 1 on a red
	local commit="$1"
	shift
	local missing=() sub ver tag in_push
	if [[ -z "$(pins "$commit")" ]]; then
		echo "FAIL: no go-appkit family pin parsed from integration/go.mod at $commit (module layout changed? teach pins() in $0)"
		return 1
	fi
	while read -r sub ver; do
		tag="${sub#/}"
		if [[ -z "$tag" ]]; then tag="$ver"; else tag="$tag/$ver"; fi
		if on_origin "$tag"; then
			continue
		fi
		in_push=false
		for pushed in "$@"; do
			if [[ "$pushed" == "$tag" ]]; then in_push=true; fi
		done
		if [[ "$in_push" == true ]]; then
			continue
		fi
		if git cat-file -e "refs/tags/$tag" 2>/dev/null; then
			missing+=("$tag is LOCAL-ONLY: push it in the same command (git push origin master $tag) or first")
		else
			missing+=("$tag does not exist: integration/go.mod pins a tag that was never created")
		fi
	done <<<"$(pins "$commit")"
	if ((${#missing[@]} > 0)); then
		echo "FAIL: pushing $commit would publish an integration pin ahead of its tag:"
		printf '  %s\n' "${missing[@]}"
		return 1
	fi
	echo "OK:   every go-appkit pin at $commit is on origin or in this push ($(wc -l <<<"$(pins "$commit")") pin(s))"
}

if [[ "${1:-}" == "--self-test" ]]; then
	scratch="$(mktemp -d /tmp/go-appkit-push-order-XXXXXX)"
	trap 'rm -rf "$scratch"' EXIT
	git clone --quiet --shared "$root" "$scratch/repo" >&2
	repo="$scratch/repo"
	cp "$0" "$repo/scripts/push-order-guard.sh"
	guard="$repo/scripts/push-order-guard.sh"
	verdict() { # verdict <label> <want-exit> <args...>
		local label="$1" want="$2" got
		shift 2
		if out="$(bash "$guard" "$@" 2>&1)"; then got=0; else got=$?; fi
		if [[ "$got" != "$want" ]]; then
			echo "self-test FAIL: $label: expected exit $want, got $got" >&2
			printf '%s\n' "$out" >&2
			return 1
		fi
		echo "self-test ok: $label (exit $got)"
	}
	verdict "HEAD, pins on origin" 0 HEAD
	git -C "$repo" -c commit.gpgSign=false commit --quiet --allow-empty -m 'self-test base'
	sed -i 's#go-appkit/cqrs v0.11.0#go-appkit/cqrs v0.11.1#' "$repo/integration/go.mod"
	git -C "$repo" -c commit.gpgSign=false commit --quiet -am 'self-test: pin a tag that is not published'
	verdict "pin to a tag that does not exist" 1 HEAD
	verdict "...still red with the tag named" 1 HEAD cqrs/v0.11.1
	git -C "$repo" -c tag.gpgSign=false tag cqrs/v0.11.1 HEAD
	verdict "pin to a local-only tag" 1 HEAD
	verdict "local-only tag pushed in the same command" 0 HEAD cqrs/v0.11.1
	exit 0
fi

if [[ $# -lt 1 || "${1:-}" == -h || "${1:-}" == --help ]]; then
	usage >&2
	exit 2
fi
commit="$1"
shift
if ! git cat-file -e "${commit}^{commit}" 2>/dev/null; then
	echo "FAIL: $commit is not a commit in this repository"
	exit 2
fi

if [[ -z "$origin_tags" ]]; then
	echo "NOTE: origin unreachable (ls-remote failed): push-order legs skipped"
	exit 0
fi
judge "$commit" "$@"
