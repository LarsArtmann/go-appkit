#!/usr/bin/env bash
# Example smoke harness (SUPERB v6 T13). The eight example dirs carry
# "[no test files]" — until now their only verification was dated
# "live-verified" claims from hand-run sessions. This script makes the
# claim mechanical: build each example hermetically, run it on an
# ephemeral port, probe its health endpoint plus one distinctive route,
# SIGTERM it, and require the graceful-shutdown line in its log.
#
#   ./scripts/example-smoke.sh            # all examples
#   ./scripts/example-smoke.sh otel lifecycle  # just these
#
# Logs and binaries land under /tmp/example-smoke-<name>*; read a failure
# log before anything can sweep /tmp.
#
# Probes are path:status pairs, or path:status:user:pass for a Basic Auth
# surface (the listing of the lifecycle example); readiness is the FIRST probe
# retried for up to 10s. user:pass holds no whitespace. A service that fails to start, answers wrong, or does not
# shut down gracefully fails its leg.

set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root" || exit 1

go_env=(env GOWORK=off "GOTOOLCHAIN=go1.27.5")
status=0

fail() {
	echo "FAIL: $*"
	status=1
}

# The prober is built ONCE per run: `go run` per poll needs seconds of toolchain
# startup under load and let the 10s readiness window expire on a service that
# was answering (2026-12-09, load ~125).
PROBE_BIN="/tmp/example-smoke-probe-$$"
(cd "$root" && "${go_env[@]}" go build -o "$PROBE_BIN" ./scripts/probe) || {
	echo "FAIL: example-smoke: the prober (scripts/probe) did not build"
	exit 1
}
trap 'rm -f "$PROBE_BIN"' EXIT

# probe <port> <path> <status> [user:pass]
probe() {
	local url="http://127.0.0.1:$1$2"
	if [[ -n "${4:-}" ]]; then
		"$PROBE_BIN" "$url" "$3" "$4" 2>/dev/null
	else
		"$PROBE_BIN" "$url" "$3" 2>/dev/null
	fi
}

smoke() {
	local name="$1" dir="$2" extra_env="$3"
	shift 3

	echo "== $name ($dir) =="

	local bin="/tmp/example-smoke-$name"
	if ! (cd "$dir" && "${go_env[@]}" go build -o "$bin" ./example) >"/tmp/example-smoke-$name-build.log" 2>&1; then
		fail "$name: build failed (see /tmp/example-smoke-$name-build.log)"
		return
	fi

	local log="/tmp/example-smoke-$name.log"
	local port pid attempt

	for attempt in 1 2; do
		port=$((18100 + RANDOM % 3000))
		rm -f "$log"

		# shellcheck disable=SC2086
		env PORT="$port" $extra_env "$bin" >"$log" 2>&1 &
		pid=$!

		local first_path first_status
		first_path="${1%%:*}"
		first_status="${1#*:}"

		local deadline=$((SECONDS + 10))
		until probe "$port" "$first_path" "$first_status"; do
			if ! kill -0 "$pid" 2>/dev/null; then
				fail "$name: exited during startup (attempt $attempt; log: $log)"
				continue 2
			fi
			if ((SECONDS > deadline)); then
				kill "$pid" 2>/dev/null
				wait "$pid" 2>/dev/null
				fail "$name: $first_path never answered $first_status within 10s (attempt $attempt)"
				continue 2
			fi
			sleep 0.2
		done
		break
	done

	kill -0 "$pid" 2>/dev/null || return

	local pair path want creds
	for pair in "$@"; do
		path="${pair%%:*}"
		want="${pair#*:}"
		if [[ "$want" == *:* ]]; then
			creds="${want#*:}"
			want="${want%%:*}"
		else
			creds=""
		fi
		if probe "$port" "$path" "$want" "${creds+"$creds"}"; then
			echo "OK:   $name $pair"
		else
			fail "$name $path did not answer $want (log: $log)"
		fi
	done

	kill -TERM "$pid" 2>/dev/null

	local wait_deadline=$((SECONDS + 10))
	while kill -0 "$pid" 2>/dev/null; do
		if ((SECONDS > wait_deadline)); then
			kill -KILL "$pid" 2>/dev/null
			fail "$name: did not exit within 10s of SIGTERM"
			return
		fi
		sleep 0.1
	done
	wait "$pid" 2>/dev/null

	if grep -q 'graceful shutdown complete' "$log"; then
		echo "OK:   $name graceful shutdown"
	else
		fail "$name: no 'graceful shutdown complete' line after SIGTERM (log: $log)"
	fi
}

targets_all=(
	"lifecycle|.|API_KEY= ENDPOINTS_PASS=smoke-pass|/health/ready:200 /:200 /endpoints:401 /endpoints:200:ops:smoke-pass"
	"security|security|API_KEY=smoke-key|/health/live:200 /api/data:401"
	"health|health|API_KEY=|/health/ready:200 /hello:200"
	"otel|otel|API_KEY=|/health:200 /users/42:200"
	"flightrecorder|flightrecorder|API_KEY=|/health/ready:200 /ok:200"
	"systemd|systemd|API_KEY=|/health/ready:200 /:200"
	"errorpages|errorpages|API_KEY=|/health:200 /no/such/page:404"
	"preset|preset|API_KEY=|/readyz:200 /hello:200 /version:200"
)

wanted=("$@")
for target in "${targets_all[@]}"; do
	IFS='|' read -r name dir extra_env probes <<<"$target"

	if ((${#wanted[@]})); then
		skip=1
		for w in "${wanted[@]}"; do
			[[ "$w" == "$name" ]] && skip=0
		done
		((skip)) && continue
	fi

	# shellcheck disable=SC2086
	smoke "$name" "$root/$dir" "$extra_env" $probes
done

if ((status == 0)); then
	echo "EXAMPLE SMOKE GREEN"
fi
exit "$status"
