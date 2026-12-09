# shellcheck shell=bash
# The pinned golangci-lint for every script of this repository.
#
# A guard must not take its linter from whatever is on PATH (2026-12-07/08:
# the release gate ran ~/go/bin/art-dupl v0.7.2 and was red on a green tree).
# The CI jobs install GOLANGCI_LINT_VERSION before they call these scripts, so
# there the PATH binary IS the pin. Locally the library resolves, in order:
#
#   1. GOLANGCI_LINT_BIN, when set: that binary, whatever its version
#      (a prebuilt one, or a deliberate comparison);
#   2. the PATH binary, when `golangci-lint --version` names the pin;
#   3. a binary built once with `go install pkg@version` into
#      $HOME/.cache/go-appkit/bin (GOLANGCI_LINT_CACHE), one per version;
#      a concurrent build is serialized through a lock file.
#
# `go run pkg@version` was tried first and dropped: it rebuilds on every
# call, and fifteen module lint runs under load did not finish in 900s.
#
# Keep GOLANGCI_LINT_VERSION in step with the two `go install` lines of
# .github/workflows/ci.yml.
#
# Usage:
#   source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/golangci.sh"
#   "${golangci_lint[@]}" config verify

GOLANGCI_LINT_VERSION="${GOLANGCI_LINT_VERSION:-2.15.0}"
GOLANGCI_LINT_PACKAGE="github.com/golangci/golangci-lint/v2/cmd/golangci-lint"

# golangci_path_version: true when the PATH binary names the pin.
golangci_path_version() {
	local version
	command -v golangci-lint >/dev/null 2>&1 || return 1
	version="${GOLANGCI_LINT_VERSION//./\\.}"
	golangci-lint --version 2>&1 | grep -q -E "(^| )v?${version}( |$)"
}

golangci_fail() {
	echo "FAIL: scripts/lib/golangci.sh: $*" >&2
	exit 1
}

if [[ -n "${GOLANGCI_LINT_BIN:-}" ]]; then
	golangci_lint=("$GOLANGCI_LINT_BIN")
elif golangci_path_version; then
	golangci_lint=(golangci-lint)
else
	golangci_cache="${GOLANGCI_LINT_CACHE:-$HOME/.cache/go-appkit/bin}"
	golangci_binary="$golangci_cache/golangci-lint-v${GOLANGCI_LINT_VERSION}"
	if [[ ! -x "$golangci_binary" ]]; then
		mkdir -p "$golangci_cache" || golangci_fail "cannot create $golangci_cache"
		exec 9>"$golangci_binary.lock"
		if ! flock -w "${GOLANGCI_LINT_BUILD_WAIT:-3600}" 9; then
			exec 9>&-
			golangci_fail "another build holds $golangci_binary.lock"
		fi
		if [[ ! -x "$golangci_binary" ]]; then
			echo "NOTE: building golangci-lint v${GOLANGCI_LINT_VERSION} once into $golangci_binary (minutes on a loaded machine)" >&2
			if ! env GOWORK=off GOFLAGS= GOTOOLCHAIN="${GOTOOLCHAIN:-go1.27.4}" GOBIN="$golangci_cache" GOPRIVATE= \
				go install "${GOLANGCI_LINT_PACKAGE}@v${GOLANGCI_LINT_VERSION}"; then
				exec 9>&-
				golangci_fail "go install ${GOLANGCI_LINT_PACKAGE}@v${GOLANGCI_LINT_VERSION} failed; set GOLANGCI_LINT_BIN to a v${GOLANGCI_LINT_VERSION} binary"
			fi
		fi
		if [[ ! -x "$golangci_cache/golangci-lint" ]]; then
			exec 9>&-
			golangci_fail "$golangci_binary was not built"
		fi
		mv "$golangci_cache/golangci-lint" "$golangci_binary"
		exec 9>&-
	fi
	# shellcheck disable=SC2034  # golangci_lint is the caller's output
	golangci_lint=("$golangci_binary")
fi
