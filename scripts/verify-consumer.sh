#!/usr/bin/env bash
# verify-consumer.sh — the fresh-consumer behavioral check as one command
# (2026-11-06, issue54 session §f37: the ad-hoc scratch-module program —
# "verify preset still builds against health v0.3.1", the health consumer
# probe — as a repo script so the claim is re-runnable).
#
# Stronger than docs/recipes/_proxycheck (build-only): a REQUIRED usage
# snippet is compiled against the exact published module@version in a
# throwaway module outside the repo (no workspace, no replace, no shared
# cache) — the consumer's API surface is proven, not just the import.
#
# Usage:
#   scripts/verify-consumer.sh [--allow <import path>]... <module>@<version> <snippet.go>
#   scripts/verify-consumer.sh [--allow <import path>]... <module>@<version>   # blank-import build only
#
# --allow is repeatable and may sit anywhere among the arguments: each named
# module is injected into the import block under an alias equal to its last
# path element (github.com/a-h/templ -> `templ`), unless the argument is
# written <alias>=<import path>; an alias that is not a Go identifier
# (letters, digits, underscores only, no leading digit, no Go keyword)
# exits 2 with the alias=<import path> fix; the same import path is
# injected once, and in blank-import builds the allowed modules join as
# blank imports (_).
# (2026-12-09: the option exists because the appshell recipe returns a
# templ.Component, so the snippet needs github.com/a-h/templ injected.)
#
# Snippet rules: a valid Go main-package file body WITHOUT the package or
# import clauses — the wrapper injects package main, an import block with
# the target module aliased as `consumer`, and compiles. Anything the
# snippet references beyond the target module must be stdlib or one of the
# modules named by --allow.
#
# Snippets live in scripts/_consumer-snippets/ (any new snippet goes
# there). The leading underscore keeps the Go tool from scanning it:
# a package-less snippet in a scanned directory breaks go list ./...
# module-wide (2026-12-09: that held every commit for twelve hours).
#
# Exit codes: 0 the snippet compiles against the published tag · 1 it does
# not (proxy, resolution, or API drift) · 2 usage.

set -euo pipefail

usage() {
	echo "usage: $0 [--allow <import path>]... <module>@<version> [<snippet.go>]"
	echo "snippets: scripts/_consumer-snippets/"
}

alias_is_go_identifier() {
	[[ "$1" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || return 1
	case "$1" in
	break | case | chan | const | continue | default | defer | else | fallthrough | for | func | go | goto | if | import | interface | map | package | range | return | select | struct | switch | type | var)
		return 1
		;;
	esac
}

allow_args=()
positional=()
while [[ $# -gt 0 ]]; do
	case "$1" in
	--allow)
		if [[ $# -lt 2 ]]; then
			usage
			exit 2
		fi
		allow_args+=("$2")
		shift 2
		;;
	*)
		positional+=("$1")
		shift
		;;
	esac
done
if [[ ${#positional[@]} -lt 1 || ${#positional[@]} -gt 2 ]]; then
	usage
	exit 2
fi

target="${positional[0]}"
snippet="${positional[1]:-}"
module="${target%@*}"
version="${target#*@}"

allow_paths=()
allow_aliases=()
declare -A allow_seen=()
for value in "${allow_args[@]}"; do
	if [[ "$value" == *=* ]]; then
		alias_name="${value%%=*}"
		import_path="${value#*=}"
	else
		alias_name=""
		import_path="$value"
	fi
	if [[ -z "$alias_name" ]]; then
		alias_name="${import_path##*/}"
	fi
	if [[ -z "$import_path" ]]; then
		usage
		exit 2
	fi
	if ! alias_is_go_identifier "$alias_name"; then
		echo "--allow $import_path: the alias \"$alias_name\" is not a Go identifier; pass it as \"alias=$import_path\", for example appkit=$import_path"
		exit 2
	fi
	if [[ -n "${allow_seen[$import_path]:-}" ]]; then
		continue
	fi
	allow_seen["$import_path"]=1
	allow_paths+=("$import_path")
	allow_aliases+=("$alias_name")
done

if [[ -z "$module" || -z "$version" || "$module" == "$target" ]]; then
	echo "usage: $0 <module>@<version> [<snippet.go>]   (target must be module@version)"
	exit 2
fi
if [[ -n "$snippet" && ! -f "$snippet" ]]; then
	echo "snippet not found: $snippet"
	exit 2
fi

floor="$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' "$(dirname "$0")/../go.work" | head -n1)"
# shellcheck source-path=SCRIPTDIR/lib
# shellcheck source=toolchain.sh
source "$(cd "$(dirname "$0")" && pwd)/lib/toolchain.sh"
toolchain="$(go_toolchain_for "$floor")"

scratch="$(mktemp -d /tmp/verify-consumer-XXXXXX)"
cleanup() {
	chmod -R u+w "$scratch" 2>/dev/null || true
	rm -rf "$scratch"
}
trap cleanup EXIT

printf 'module verifyconsumer\n\ngo %s\n\nrequire %s %s\n' "$floor" "$module" "$version" >"$scratch/go.mod"

if [[ -n "$snippet" ]]; then
	{
		echo "package main"
		echo
		if [[ ${#allow_paths[@]} -eq 0 ]]; then
			echo "import consumer \"$module\""
		else
			echo "import ("
			printf '\tconsumer "%s"\n' "$module"
			echo
			for i in "${!allow_paths[@]}"; do
				printf '\t%s "%s"\n' "${allow_aliases[$i]}" "${allow_paths[$i]}"
			done
			echo ")"
		fi
		echo
		cat "$snippet"
	} >"$scratch/main.go"
else
	{
		echo "package main"
		echo
		if [[ ${#allow_paths[@]} -eq 0 ]]; then
			echo "import _ \"$module\""
		else
			echo "import ("
			printf '\t_ "%s"\n' "$module"
			echo
			for i in "${!allow_paths[@]}"; do
				printf '\t_ "%s"\n' "${allow_paths[$i]}"
			done
			echo ")"
		fi
		echo
		echo "func main() {}"
	} >"$scratch/main.go"
fi

echo "== fresh consumer: $module@$version (snippet: ${snippet:-blank import}) =="
# tidy and build MUST share one env: one GOPROXY, one FRESH GOMODCACHE.
# A split (build inheriting machine defaults) resolves the tag twice
# through different paths — and when a tag ever moves between resolution
# and build, or the shared cache holds a stale zip, you get a phantom
# SECURITY ERROR: checksum mismatch (the 2026-11-07 four-tag wave hit).
# GOPRIVATE stays machine-default on purpose: the fleet resolves via VCS.
consumer_cache="$(mktemp -d /tmp/verify-consumer-cache-XXXXXX)"
export GOWORK=off
export GOTOOLCHAIN="$toolchain"
export GOPROXY=https://proxy.golang.org
export GOMODCACHE="$consumer_cache"
(cd "$scratch" && go mod tidy >/dev/null && go build ./...)
echo "OK: $module@$version serves the consumer surface as published"
