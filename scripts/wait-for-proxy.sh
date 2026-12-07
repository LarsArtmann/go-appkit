#!/usr/bin/env bash
# wait-for-proxy.sh — block until proxy.golang.org serves every given module
# version. The release ritual's order is "push the tag, wait for the proxy,
# then push master" (AGENTS "Release ordering when integration already pins
# the module"); this script is the wait.
#
# Damage class (2026-12-07): scripts/tag-module.sh pushed master and the tags
# in ONE command, so the first CI run on master could resolve a module's FIRST
# tag before the proxy served it (proxy-smoke red on a tree that was green
# locally). Now the tags leave first and master waits here.
#
# Usage:
#   scripts/wait-for-proxy.sh <module>@<version> [<module>@<version> ...]
#   scripts/wait-for-proxy.sh --timeout 10m --interval 20s <module>@<version>
#   scripts/wait-for-proxy.sh --self-test
#
# Every probe is `go list -m -json <module>@<version>` with the proxy FORCED
# (GOPROXY=https://proxy.golang.org, no `direct` fallback, the host's
# GOPRIVATE and GOFLAGS cleared, a throwaway module cache, no workspace), so a
# version that only a local clone or an earlier VCS download could satisfy is
# NOT served. The first probe waits one interval, so a freshly pushed tag is
# visible on GitHub before the proxy is asked (a 404 the proxy cached before
# the tag existed can stick for about 45 minutes). Defaults: timeout 15m,
# interval 15s. Needs the network.
#
# Exit codes: 0 served · 1 not served within the timeout (or an invalid
# target) · 2 usage. On exit 1 the tags are already on origin: wait, re-run
# this script with the same arguments, and push master only after exit 0.
# Never move a tag.

set -euo pipefail

timeout="15m"
interval="15s"
self_test=false
targets=()
while (($# > 0)); do
	case "$1" in
	--timeout)
		timeout="${2:?--timeout needs a value}"
		shift 2
		;;
	--interval)
		interval="${2:?--interval needs a value}"
		shift 2
		;;
	--self-test)
		self_test=true
		shift
		;;
	-h* | --help)
		# The header IS the help text: print it up to the code, whatever its length.
		sed -n '2,/^set -euo pipefail/p' "$0" | sed '$d'
		exit 0
		;;
	-*)
		echo "unknown flag: $1" >&2
		exit 2
		;;
	*)
		targets+=("$1")
		shift
		;;
	esac
done

[[ "$timeout" =~ ^[0-9]+(s|m|h)$ ]] || {
	echo "usage: --timeout takes a number with one unit: 30s, 10m or 2h (got: $timeout)" >&2
	exit 2
}
[[ "$interval" =~ ^[0-9]+(s|m|h)$ ]] || {
	echo "usage: --interval takes a number with one unit: 30s, 10m or 2h (got: $interval)" >&2
	exit 2
}

# seconds <duration>: a number with one unit (s, m or h) as whole seconds.
seconds() {
	local n="${1//[!0-9]/}" unit="${1//[0-9]/}"
	case "$unit" in
	s) echo "$n" ;;
	m) echo "$((n * 60))" ;;
	h) echo "$((n * 3600))" ;;
	esac
}

timeout_seconds="$(seconds "$timeout")"

scratch="$(mktemp -d /tmp/go-appkit-wait-for-proxy-XXXXXX)"
trap 'rm -rf "$scratch"' EXIT
mkdir -p "$scratch/run"

# served <target>: exit 0 when proxy.golang.org answers the module version.
served() {
	(
		cd "$scratch/run"
		GOWORK=off GOFLAGS='' GOPROXY="https://proxy.golang.org" GONOPROXY='' GOPRIVATE='' GONOSUMDB='' GOMODCACHE="$scratch/modcache" \
			go list -m -json "$1" >/dev/null 2>&1
	)
}

# wait_targets <module>@<version> ...: poll every $interval until every target
# is served or $timeout has passed. Prints one OK line per served target and
# one FAIL line per target that was not served in time.
wait_targets() {
	local deadline=$((SECONDS + timeout_seconds)) target
	local -a pending=("$@") still=() missed=()
	sleep "$interval"
	while ((${#pending[@]} > 0)); do
		still=()
		for target in "${pending[@]}"; do
			if served "$target"; then
				echo "OK:   $target is served by proxy.golang.org"
			elif ((SECONDS >= deadline)); then
				echo "FAIL: $target is not served by proxy.golang.org after $timeout"
				missed+=("$target")
			else
				still+=("$target")
			fi
		done
		pending=("${still[@]}")
		if ((${#pending[@]} > 0)); then
			sleep "$interval"
		fi
	done
	return "$((${#missed[@]} > 0))"
}

if [[ "$self_test" == true ]]; then
	published="github.com/larsartmann/go-appkit/appshell@v0.1.0"
	never="github.com/larsartmann/go-appkit/appshell@v0.0.0-wait-for-proxy-self-test"
	if wait_targets "$published" >"$scratch/leg1.log" 2>&1; then
		echo "self-test leg 1 (green, a published version): OK"
	else
		echo "self-test leg 1 (green) FAILED: the proxy did not serve $published (offline?)" >&2
		cat "$scratch/leg1.log" >&2
		exit 1
	fi
	timeout="3s"
	interval="1s"
	timeout_seconds="$(seconds "$timeout")"
	if wait_targets "$never" >"$scratch/leg2.log" 2>&1; then
		echo "self-test leg 2 (born-red, a version that exists nowhere) FAILED: the wait returned 0" >&2
		exit 1
	fi
	if grep -qF "FAIL: $never is not served by proxy.golang.org after 3s" "$scratch/leg2.log"; then
		echo "self-test leg 2 (born-red, a version that exists nowhere): OK"
	else
		echo "self-test leg 2 (born-red) FAILED: no FAIL line in:" >&2
		cat "$scratch/leg2.log" >&2
		exit 1
	fi
	echo "WAIT FOR PROXY SELF-TEST: both legs behave"
	exit 0
fi

if ((${#targets[@]} == 0)); then
	echo "usage: $0 [--timeout <duration>] [--interval <duration>] <module>@<version> [<module>@<version> ...] | --self-test" >&2
	exit 2
fi
module=""
version=""
for target in "${targets[@]}"; do
	module="${target%@*}"
	version="${target##*@}"
	if [[ "$target" != *@* || "$target" == *@*@* || -z "$module" || -z "$version" ]]; then
		echo "usage: every target is <module>@<version> (got: $target)" >&2
		exit 2
	fi
done

if wait_targets "${targets[@]}"; then
	echo "WAIT FOR PROXY: every target is served by proxy.golang.org"
else
	cat >&2 <<'EOF'
The tags are on origin, but the proxy does not serve them yet. A 404 that the proxy cached before the tag existed can stick for about 45 minutes (AGENTS "Release ordering"). Nothing is lost: wait, re-run this script with the same arguments, and push master only after it exits 0. Never move a tag.
EOF
	exit 1
fi
