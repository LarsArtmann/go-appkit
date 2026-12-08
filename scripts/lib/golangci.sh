# shellcheck shell=bash
# The pinned golangci-lint for every script of this repository.
#
# A guard must not take its linter from PATH (2026-12-07/08: the release gate
# ran ~/go/bin/art-dupl v0.7.2 and was red on a green tree). The CI jobs
# install v2.15.0; this is the same version, run from the module cache, so a
# stale binary on PATH cannot decide a verdict. `go run pkg@version` ignores
# the directory's module and GOWORK.
#
# Keep GOLANGCI_LINT_VERSION in step with the two `go install` lines of
# .github/workflows/ci.yml.
#
# Usage:
#   source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/golangci.sh"
#   "${golangci_lint[@]}" config verify

GOLANGCI_LINT_VERSION="${GOLANGCI_LINT_VERSION:-2.15.0}"
golangci_lint=(go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v${GOLANGCI_LINT_VERSION}")
