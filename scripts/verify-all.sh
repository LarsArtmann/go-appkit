#!/usr/bin/env bash
# scripts/verify-all.sh — the full hermetic verify loop: per-module build +
# vet + test -race, then sequential per-module golangci-lint.
#
# Encodes the documented AGENTS.md loop as one command. Every module verifies
# with GOWORK=off (consumer-style resolution, how published tags are built)
# and a concrete patched toolchain (the machine default is GOTOOLCHAIN=local,
# which cannot switch). The go directive is major.minor (`go 1.27`) since the
# 2026-11-22 reset, and GOTOOLCHAIN rejects a partial name — `go1.27` is
# "a language version but not a toolchain version" (proven 2026-11-22) — so
# scripts/lib/toolchain.sh maps the floor to a concrete patched toolchain
# (patch-level directives are used verbatim). Lint
# runs SEQUENTIALLY,
# one module at a time: concurrent golangci-lint processes race on the shared
# build cache (/mnt/buildcache) and under-report findings (verified
# 2026-08-18). Output per module lands in a log file under LOG_DIR and the
# verdict is printed to stdout — never swallow this script's output through
# head/tail (the exit-code-swallowing incident class, AGENTS.md Gotchas).
#
# Usage: scripts/verify-all.sh [--quiet[=LOADMAX]] [--skip-tests] [--skip-lint] [module ...]
#        modules are given as directory names (use "." for the root module)
#        --quiet re-execs the whole loop through scripts/quiet-run.sh (the
#        mechanical quiet gate, default load1 max 64 = the 17-49 §e2 sweep
#        threshold; waits up to 1h for a quiet window, evidence to stderr +
#        $QUIET_RUN_LOG). Exit 2 = the window never opened.
set -euo pipefail

cd "$(git rev-parse --show-toplevel 2>/dev/null || echo .)"

SKIP_TESTS=false
SKIP_LINT=false
QUIET=false
QUIET_LOAD=64
MODULES=()
for arg in "$@"; do
	case "$arg" in
	--skip-tests) SKIP_TESTS=true ;;
	--skip-lint) SKIP_LINT=true ;;
	--quiet) QUIET=true ;;
	--quiet=*)
		QUIET=true
		QUIET_LOAD="${arg#--quiet=}"
		;;
	*) MODULES+=("$arg") ;;
	esac
done

if [[ $QUIET == true ]]; then
	args=()
	for a in "$@"; do
		case "$a" in --quiet | --quiet=*) ;; *) args+=("$a") ;; esac
	done
	exec scripts/quiet-run.sh --load-max "$QUIET_LOAD" --wait 3600 -- scripts/verify-all.sh "${args[@]}"
fi

if [[ ${#MODULES[@]} -eq 0 ]]; then
	MODULES=(".")
	for d in */go.mod; do MODULES+=("${d%/go.mod}"); done
fi

GO_DIRECTIVE=$(awk '/^go /{print $2; exit}' go.mod)
if [[ -z "$GO_DIRECTIVE" ]]; then
	echo "FATAL: could not read the go directive from go.mod" >&2
	exit 2
fi
# shellcheck source-path=SCRIPTDIR/lib
# shellcheck source=toolchain.sh
source "$(cd "$(dirname "$0")" && pwd)/lib/toolchain.sh"
GOTOOLCHAIN="$(go_toolchain_for "$GO_DIRECTIVE")"
export GOTOOLCHAIN
export GOWORK=off
export CGO_ENABLED=1

# Fail-fast toolchain preflight (2026-11-23): prove the resolved toolchain
# actually exists BEFORE burning a full sweep — 15 modules of red ending in
# "invalid toolchain" is the failure shape this replaces.
if ! GOTOOLCHAIN="$GOTOOLCHAIN" go version >/dev/null 2>&1; then
	echo "FATAL: GOTOOLCHAIN=$GOTOOLCHAIN is not available: $(GOTOOLCHAIN="$GOTOOLCHAIN" go version 2>&1 | head -2)" >&2
	echo "Hint: this box may be offline and the toolchain uncached; set APPKIT_TOOLCHAIN_PATCH to a cached patch release (scripts/lib/toolchain.sh)." >&2
	exit 2
fi

# Logs live off /tmp (2026-12-09: the three lint logs of a red run were gone
# before they were read, AGENTS.md "Evidence off /tmp"); VERIFY_LOG_DIR moves
# them, and runs older than 30 days are trashed on the way in.
LOG_DIR="${VERIFY_LOG_DIR:-$HOME/.cache/go-appkit/verify-all/$(date +%Y%m%d-%H%M%S)}"
mkdir -p "$LOG_DIR"
find "$(dirname "$LOG_DIR")" -mindepth 1 -maxdepth 1 -type d -mtime +30 -exec trash {} + 2>/dev/null || true
FAILED=()
STARTED=$SECONDS

echo "verify-all: modules=${MODULES[*]}"
echo "verify-all: go directive=$GO_DIRECTIVE"
echo "verify-all: GOTOOLCHAIN=$GOTOOLCHAIN logs=$LOG_DIR"
verdict() {
	local name="$1" code="$2" log="$3"
	if [[ $code -eq 0 ]]; then
		echo "PASS  $name  EXIT=0  ($(wc -l <"$log") lines)"
	else
		echo "FAIL  $name  EXIT=$code  log=$log"
		tail -30 "$log"
		FAILED+=("$name")
	fi
}

if [[ $SKIP_TESTS == false ]]; then
	for mod in "${MODULES[@]}"; do
		log="$LOG_DIR/$(echo "$mod" | tr '/' '_')_test.log"
		echo "--- test $mod ---"
		if (cd "$mod" && go build ./... && go vet ./... && go test ./... -race -count=1) >"$log" 2>&1; then
			verdict "$mod test" 0 "$log"
		else
			verdict "$mod test" $? "$log"
		fi
	done
fi

# Templ freshness (2026-12-07): the local twin of CI's `templ-fresh` job. An
# automated format pass can rewrite a *.templ without regenerating its
# *_templ.go; on 2026-12-07 that stayed unnoticed locally and CI was red for
# twelve hours. The guard needs the pinned generator in the module cache.
if [[ $SKIP_TESTS == false ]]; then
	log="$LOG_DIR/templ-fresh.log"
	echo "--- templ-fresh ---"
	if ./scripts/check-templ-fresh.sh >"$log" 2>&1; then
		verdict "templ-fresh" 0 "$log"
	else
		verdict "templ-fresh" "$?" "$log"
	fi
fi

if [[ $SKIP_LINT == false ]]; then
	# The pinned linter (scripts/lib/golangci.sh), never a PATH binary of
	# another version; GOLANGCI_LINT=1 lints with the PATH binary instead.
	# The timeout is 30m: the linter's own 1m default expired three modules
	# at load ~230 on 2026-12-09 (exit 4) that pass in under a minute when
	# the box is calm; GOLANGCI_LINT_TIMEOUT overrides it.
	if [[ "${GOLANGCI_LINT:-}" == 1 ]]; then
		golangci_lint=(golangci-lint)
	else
		# shellcheck source-path=SCRIPTDIR/lib
		# shellcheck source=golangci.sh
		source "$(cd "$(dirname "$0")" && pwd)/lib/golangci.sh"
	fi
	for mod in "${MODULES[@]}"; do
		log="$LOG_DIR/$(echo "$mod" | tr '/' '_')_lint.log"
		echo "--- lint $mod ---"
		# Guarded like the test loop: a bare nonzero lint exit under set -e
		# aborts the script BEFORE the verdict line, swallowing the findings
		# into the per-module log (CI's fleet-lint died this way on httpx,
		# 2026-11-08 — exit 1 at "--- lint httpx ---", zero findings shown).
		if [[ "$mod" == "integration" ]]; then
			if (cd "$mod" && GOWORK=off "${golangci_lint[@]}" run --timeout "${GOLANGCI_LINT_TIMEOUT:-30m}" ./...) >"$log" 2>&1; then
				verdict "$mod lint" 0 "$log"
			else
				verdict "$mod lint" $? "$log"
			fi
		else
			if (cd "$mod" && "${golangci_lint[@]}" run --timeout "${GOLANGCI_LINT_TIMEOUT:-30m}" ./...) >"$log" 2>&1; then
				verdict "$mod lint" 0 "$log"
			else
				verdict "$mod lint" $? "$log"
			fi
		fi
	done
fi

ELAPSED=$((SECONDS - STARTED))
echo "verify-all: ${ELAPSED}s elapsed, logs in $LOG_DIR"
if [[ ${#FAILED[@]} -gt 0 ]]; then
	echo "verify-all: FAILED modules: ${FAILED[*]}"
	exit 1
fi
echo "verify-all: ALL GREEN"
