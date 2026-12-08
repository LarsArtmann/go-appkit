#!/usr/bin/env bash
# tag-module.sh — the release dance (AGENTS Release Ritual steps 2-5) as one
# command (2026-11-06, issue54 session §e9: "tag → tidy → go.sum commit →
# re-tag is mechanical but easy to order wrong; I moved a tag twice").
#
# What it does, in order:
#   1. Refuses on a dirty tree — a dirty tree under the tag is the mid-train
#      class the daemon makes common.
#   2. Creates each annotated tag with the --message (refuses if the tag
#      exists — "exactly once").
#   3. (--tidy-integration) resolves integration against the NEW tags through
#      the LOCAL repo: an insteadOf rewrite passed as GIT_CONFIG_* environment
#      (no git config is written; the rewrite reaches the git the module
#      cache runs, which a --local rewrite did not — proven 2026-12-08),
#      `go get <module>@<version>` + `go mod tidy` hermetically, the pin
#      fixture (integration/pin_drift_test.go) re-pinned, then ONE commit of
#      integration/go.mod, go.sum and the fixture. The tags point at the
#      commit before it, which is right: integration is never part of a
#      module's tag, and master must carry the pin before it leaves (the
#      push-order guard, step 5).
#   4. Runs scripts/pre-tag-checks.sh over every tag (all standing guards +
#      tagged artifacts + tagged-CHANGELOG dating).
#   5. Pushes the tags, waits until proxy.golang.org serves them
#      (scripts/wait-for-proxy.sh), then pushes master, unless --no-push.
#      Right before the first push the push-order guard runs once more
#      (scripts/check-push-order.sh): master must not leave before a tag it
#      pins (the 2026-12-03 incident). The order changed on 2026-12-07: one
#      push for both let CI resolve a module's first tag before the proxy
#      had it.
#      Between the wait and the master push the proxy-resolution pass runs
#      by default (scripts/check-gosum-canonical.sh integration: the gate
#      deferred that leg inside the release window, so this is the first
#      moment the proxy can answer it); --skip-proxy-pass opts out.
#
# What it deliberately does NOT do: date the CHANGELOG, update AGENTS/
# FEATURES release state, or run the API-break diff — those are judgment
# calls the ritual keeps manual (steps 1-3); this script is the mechanical
# tail. Run it only after they are done.
#
# --tidy-integration commits with the hooks that are wired (AGENTS gotcha
# "Commit hooks live in .githooks"): `./scripts/install-hooks.sh --check`
# tells whether any guard runs on that commit.
#
# Usage:
#   scripts/tag-module.sh --message "<semantic delta>" <tag> [<tag>...]
#   scripts/tag-module.sh --message "..." --no-push <tag>       # dry tail
#   scripts/tag-module.sh --message "..." --skip-proxy-pass <tag>  # master without the go.sum pass
#   scripts/tag-module.sh --message "..." --tidy-integration health/vX.Y.Z
#
# Exit codes: 0 pushed (or --no-push green) · 1 any step failed · 2 usage.

set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

message=""
push=true
tidy_integration=false
skip_proxy_pass=false
tags=()
while (($# > 0)); do
	case "$1" in
	--message)
		message="${2:?--message needs a value}"
		shift 2
		;;
	--no-push)
		push=false
		shift
		;;
	--skip-proxy-pass)
		skip_proxy_pass=true
		shift
		;;
	--tidy-integration)
		tidy_integration=true
		shift
		;;
	-h* | --help)
		# The header IS the help text: print it up to the code, whatever its length.
		sed -n '2,/^set -euo pipefail/p' "$0" | sed '$d'
		exit 0
		;;
	-*)
		echo "unknown flag: $1"
		exit 2
		;;
	*)
		tags+=("$1")
		shift
		;;
	esac
done

if ((${#tags[@]} == 0)); then
	echo "usage: $0 --message \"<semantic delta>\" <tag> [<tag>...] [--no-push] [--tidy-integration] [--skip-proxy-pass]"
	exit 2
fi
if [[ -z "$message" ]]; then
	echo "FAIL: --message is required (annotated tags state the semantic delta — docs: prefix for doc-only releases)"
	exit 2
fi

for tag in "${tags[@]}"; do
	if git cat-file -e "${tag}^{commit}" 2>/dev/null; then
		echo "FAIL: tag $tag already exists — annotated tags are created exactly once"
		exit 1
	fi
done

# 1) Tree hygiene.
if [[ -n "$(git status --porcelain)" ]]; then
	echo "FAIL: tree is dirty — commit first:"
	git status --porcelain
	exit 1
fi

floor="$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' go.work | head -n1)"
# shellcheck source-path=SCRIPTDIR/lib
# shellcheck source=toolchain.sh
source "$(cd "$(dirname "$0")" && pwd)/lib/toolchain.sh"
toolchain="$(go_toolchain_for "$floor")"

# module_path_and_version <tag> → "<module> <version>" for the pin bump.
module_path_and_version() {
	local tag="$1"
	if [[ "$tag" == */v* ]]; then
		echo "github.com/larsartmann/go-appkit/${tag%%/v*} v${tag##*/v}"
	else
		echo "github.com/larsartmann/go-appkit $tag"
	fi
}

# The module version every tag publishes, for the proxy wait before master
# leaves: `vX.Y.Z` is the root module, `name/vX.Y.Z` the module in `name/`.
targets=()
for tag in "${tags[@]}"; do
	if [[ "$tag" == */v* ]]; then
		targets+=("github.com/larsartmann/go-appkit/${tag%%/v*}@v${tag##*/v}")
	else
		targets+=("github.com/larsartmann/go-appkit@$tag")
	fi
done

# 2) Annotated tags, exactly once each.
for tag in "${tags[@]}"; do
	echo "== tag $tag =="
	git tag -a "$tag" -m "$message"
done

# 3) The integration pin bump, against the tags that now exist locally.
if [[ "$tidy_integration" == true ]]; then
	echo "== integration pins ${tags[*]} (insteadOf rewrite through GIT_CONFIG_*) =="
	gets=()
	for tag in "${tags[@]}"; do
		read -r path version <<<"$(module_path_and_version "$tag")"
		gets+=("$path@$version")
	done
	(
		cd integration
		export GIT_CONFIG_COUNT=1
		export GIT_CONFIG_KEY_0="url.$root.insteadOf"
		export GIT_CONFIG_VALUE_0="https://github.com/larsartmann/go-appkit"
		GOWORK=off GOTOOLCHAIN="$toolchain" GOFLAGS='' go get "${gets[@]}"
		GOWORK=off GOTOOLCHAIN="$toolchain" GOFLAGS='' go mod tidy
	)
	for tag in "${tags[@]}"; do
		read -r path version <<<"$(module_path_and_version "$tag")"
		sed -i -E "s|(\"$path\"[[:space:]]*:[[:space:]]*)\"v[0-9.]+\"|\1\"$version\"|" integration/pin_drift_test.go
		if ! grep -qE "\"$path\"[[:space:]]*:[[:space:]]*\"$version\"" integration/pin_drift_test.go; then
			echo "FAIL: $path is not in the documentedPins fixture (integration/pin_drift_test.go) — add its row by hand, then continue by hand (AGENTS.md release ritual step 6)"
			exit 1
		fi
	done
	(cd integration && gofmt -w pin_drift_test.go)
	if [[ -z "$(git status --porcelain -- integration)" ]]; then
		echo "NOTE: the pins were already current — no integration commit"
	else
		git add integration/go.mod integration/go.sum integration/pin_drift_test.go
		git commit -q -m "chore(deps): pin integration to ${tags[*]}" -- integration/go.mod integration/go.sum integration/pin_drift_test.go
		echo "COMMITTED: integration pins ${tags[*]} ($(git rev-parse --short HEAD))"
	fi
fi
# 4) The full pre-tag gate (guards + tagged artifacts + tagged CHANGELOGs).
./scripts/pre-tag-checks.sh "${tags[@]}"

# 5) Push-order guard, then push (2026-12-04). The gate above ran the same
#    guard; this is the belt at the push itself, where a checkout with inert
#    hooks has nothing else between the gate and `git push`.
./scripts/check-push-order.sh master "${tags[@]}"
if [[ "$push" == true ]]; then
	# The tags alone first, then master once the proxy serves them (2026-12-07):
	# one `git push origin master <tags>` let the first CI run on master resolve
	# a module's FIRST tag before proxy.golang.org had it (proxy-smoke red on a
	# green tree). A wait that times out exits here with the tags on origin and
	# master unpushed: re-run the wait, never move a tag.
	git push origin "${tags[@]}"
	./scripts/wait-for-proxy.sh "${targets[@]}"
	if [[ "$skip_proxy_pass" != true ]]; then
		# The proxy-resolution pass the gate deferred inside the release window
		# (AGENTS release ritual step 6): this is the first moment the proxy can
		# answer it. A red pass stops here, with the tags on origin and master
		# unpushed: fix the cause and push master by hand, never move a tag.
		echo "== integration/go.sum against proxy + sumdb (the default; --skip-proxy-pass opts out) =="
		echo "      a red pass stops the script here: the tags are on origin and master is NOT pushed; repair integration/go.sum (AGENTS.md Gotchas, 'Stale go VCS cache after a re-tag'), commit, re-run ./scripts/check-gosum-canonical.sh integration until green, then push master. Never move a tag."
		./scripts/check-gosum-canonical.sh integration
	else
		echo "SKIPPED: the proxy-resolution pass (--skip-proxy-pass given): integration/go.sum was not checked against proxy + sumdb before master leaves"
	fi
	git push origin master
	echo "PUSHED: ${tags[*]}, then master after the proxy served them"
else
	proxy_step=" && ./scripts/check-gosum-canonical.sh integration"
	if [[ "$skip_proxy_pass" == true ]]; then
		proxy_step=""
	fi
	echo "GREEN (no push): ${tags[*]} — push with: git push origin ${tags[*]} && ./scripts/wait-for-proxy.sh ${targets[*]}${proxy_step} && git push origin master"
fi
