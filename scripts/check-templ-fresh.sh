#!/usr/bin/env bash
# Templ freshness guard (2026-12-07): every committed *_templ.go must equal
# what the PINNED generator produces from its .templ source, and every .templ
# must be formatted with the PINNED formatter (`templ@<version> fmt -fail .`).
#
# Damage class (2026-12-07): an automated format pass rewrote
# appshell/frame.templ and did not regenerate appshell/frame_templ.go. Nothing
# local noticed, CI's `templ-fresh` job stayed red for twelve hours, and it
# blocked a release until someone ran the generator by hand. The template had
# landed unformatted (the generator does not format), so a format leg runs
# first: it stops the next such rewrite at the commit that lands it. This
# script is the local twin of that CI job (.github/workflows/ci.yml, job
# `templ-fresh`): run it after any change to a template or its generated file,
# and before a tag (it rides scripts/pre-tag-checks.sh and
# scripts/verify-all.sh).
#
# Usage:
#   scripts/check-templ-fresh.sh              # every module that tracks *.templ
#   scripts/check-templ-fresh.sh --self-test  # prove the green leg and the two born-red legs
#
# The generator version is the `github.com/a-h/templ` require of the module
# that owns the templates, never the machine's templ CLI. The templates are
# copied into a scratch directory, generated there with
# `go run github.com/a-h/templ/cmd/templ@<version> generate`, and every
# generated file is compared with the committed one; before that, the same
# pinned version runs `fmt -fail` on the copies (a format failure is reported
# alone, with its fix line). The working tree is never written. Offline it
# runs once the pinned module is in the module cache.
#
# Exit codes: 0 fresh · 1 stale or unformatted (or a template module with no
# pinned generator) · 2 usage.

set -euo pipefail

if [[ "${1:-}" == "--self-test" ]]; then
	self_test=true
elif (($# > 0)); then
	echo "usage: $0 [--self-test]" >&2
	exit 2
else
	self_test=false
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source-path=SCRIPTDIR/lib
# shellcheck source=toolchain.sh
source "$(cd "$(dirname "$0")" && pwd)/lib/toolchain.sh"

scratch="$(mktemp -d /tmp/go-appkit-templ-fresh-XXXXXX)"
trap 'rm -rf "$scratch"' EXIT

# check_module <repo-root> <module-dir, absolute>: generate the module's
# tracked templates in a scratch copy (after `fmt -fail` on the same copies)
# and compare every generated file with the committed one. Returns 1 and
# prints one FAIL line per unformatted module or stale file.
check_module() {
	local repo="$1" mod="$2"
	local rel="${mod#"$repo"/}"
	if [[ "$rel" == "$mod" ]]; then
		rel="."
	fi
	local version directive toolchain
	version="$(awk '$1 == "github.com/a-h/templ" { print $2; exit }' "$mod/go.mod")"
	if [[ -z "$version" ]]; then
		echo "FAIL: $rel tracks templates but its go.mod does not require github.com/a-h/templ (no pinned generator)"
		return 1
	fi
	directive="$(awk '/^go /{ print $2; exit }' "$mod/go.mod")"
	toolchain="$(go_toolchain_for "$directive")"

	local work="$scratch/work/$rel"
	mkdir -p "$work"
	local template rel_template
	while IFS= read -r template; do
		rel_template="${template#"$rel"/}"
		if [[ "$rel_template" == "$template" ]]; then
			rel_template="${template#./*/}"
		fi
		mkdir -p "$work/$(dirname "$rel_template")"
		cp "$repo/$template" "$work/$rel_template"
	done < <(git -C "$repo" ls-files -- "$rel/*.templ")

	local format_output
	if ! format_output="$(cd "$work" && GOWORK=off GOTOOLCHAIN="$toolchain" GOFLAGS='' go run "github.com/a-h/templ/cmd/templ@$version" fmt -fail . 2>&1)"; then
		echo "FAIL: $rel: a template is not formatted with the pinned formatter (github.com/a-h/templ $version). Fix: cd $rel && GOWORK=off GOTOOLCHAIN=$toolchain go run github.com/a-h/templ/cmd/templ@$version fmt . && go run github.com/a-h/templ/cmd/templ@$version generate"
		printf '%s\n' "$format_output"
		return 1
	fi

	local output
	if ! output="$(cd "$work" && GOWORK=off GOTOOLCHAIN="$toolchain" GOFLAGS='' go run "github.com/a-h/templ/cmd/templ@$version" generate 2>&1)"; then
		echo "FAIL: $rel: the pinned generator (github.com/a-h/templ $version) did not run:"
		printf '%s\n' "$output"
		return 1
	fi

	local generated rel_generated committed stale=0 count=0
	while IFS= read -r generated; do
		count=$((count + 1))
		rel_generated="${generated#"$work"/}"
		committed="$mod/$rel_generated"
		if [[ ! -f "$committed" ]]; then
			echo "FAIL: $rel/$rel_generated is not generated (the file is missing)"
			stale=1
		elif ! cmp -s "$generated" "$committed"; then
			echo "FAIL: $rel/$rel_generated is stale against its .templ source. Fix: cd $rel && GOWORK=off GOTOOLCHAIN=$toolchain go run github.com/a-h/templ/cmd/templ@$version generate"
			stale=1
		fi
	done < <(find "$work" -type f -name '*_templ.go' | sort)

	if ((stale)); then
		echo "STALE: $rel: $count template(s) checked against github.com/a-h/templ $version"
	else
		echo "OK:   $rel: $count template(s) equal the pinned generator's output (github.com/a-h/templ $version)"
	fi
	return "$stale"
}

# templ_fresh <repo-root>: every tracked *.templ of the repository, grouped by
# the module that owns it (the nearest ancestor directory with a go.mod).
templ_fresh() {
	local repo="$1"
	local -a templates=()
	while IFS= read -r template; do templates+=("$template"); done < <(git -C "$repo" ls-files -- '*.templ')
	if ((${#templates[@]} == 0)); then
		echo "TEMPL FRESH: no tracked *.templ file in $repo"
		return 0
	fi

	local status=0 template dir
	local -A seen=()
	for template in "${templates[@]}"; do
		dir="$(dirname "$repo/$template")"
		while [[ "$dir" != "/" && ! -f "$dir/go.mod" ]]; do
			dir="$(dirname "$dir")"
		done
		if [[ ! -f "$dir/go.mod" ]]; then
			echo "FAIL: $template: no go.mod above it (a template outside every module)"
			status=1
			continue
		fi
		if [[ -n "${seen["$dir"]:-}" ]]; then
			continue
		fi
		seen["$dir"]=1
		if ! check_module "$repo" "$dir"; then
			status=1
		fi
	done
	return "$status"
}

# self_test proves all three legs on a throwaway git repository under the scratch
# directory: the generator's real output passes, an appended line fails, and a
# space-indented element fails the format leg.
self_test() {
	local demo="$scratch/selftest"
	local version toolchain
	version="$(awk '$1 == "github.com/a-h/templ" { print $2; exit }' "$root/appshell/go.mod")"
	toolchain="$(go_toolchain_for "$(awk '/^go /{ print $2; exit }' "$root/appshell/go.mod")")"
	mkdir -p "$demo"
	git -C "$demo" init -q
	printf 'module example.com/demo\n\ngo 1.27\n\nrequire (\n\tgithub.com/a-h/templ %s\n)\n' "$version" >"$demo/go.mod"
	cat >"$demo/demo.templ" <<'EOF'
package demo

templ Hello() {
	<p>hello</p>
}
EOF
	git -C "$demo" add go.mod demo.templ
	(cd "$demo" && GOWORK=off GOTOOLCHAIN="$toolchain" GOFLAGS='' go run "github.com/a-h/templ/cmd/templ@$version" generate) >/dev/null
	git -C "$demo" add demo_templ.go

	if templ_fresh "$demo" >"$scratch/leg1.log" 2>&1; then
		echo "self-test leg 1 (green, the generator's own output): OK"
	else
		echo "self-test leg 1 (green) FAILED, the fresh copy was reported stale:" >&2
		cat "$scratch/leg1.log" >&2
		return 1
	fi

	echo "// stale on purpose" >>"$demo/demo_templ.go"
	if templ_fresh "$demo" >"$scratch/leg2.log" 2>&1; then
		echo "self-test leg 2 (born-red, an appended line) FAILED: the stale copy passed" >&2
		return 1
	fi
	if grep -q 'FAIL: .*demo_templ.go is stale' "$scratch/leg2.log"; then
		echo "self-test leg 2 (born-red, an appended line): OK"
	else
		echo "self-test leg 2 (born-red) FAILED: no stale line for demo_templ.go in:" >&2
		cat "$scratch/leg2.log" >&2
		return 1
	fi

	# Leg 3 (born-red, an unformatted template): an element indented with four
	# spaces instead of a tab, which the pinned formatter rewrites (the machine
	# CLI would too). Should a future pinned version accept it, the leg fails
	# loudly and the sample is replaced.
	cat >>"$demo/demo.templ" <<'EOF'

templ Bye() {
    <p>bye</p>
}
EOF
	if templ_fresh "$demo" >"$scratch/leg3.log" 2>&1; then
		echo "self-test leg 3 (born-red, an unformatted template) FAILED: the format leg passed it" >&2
		return 1
	fi
	if grep -qF 'FAIL: .: a template is not formatted' "$scratch/leg3.log"; then
		echo "self-test leg 3 (born-red, an unformatted template): OK"
	else
		echo "self-test leg 3 (born-red) FAILED: no format line in:" >&2
		cat "$scratch/leg3.log" >&2
		return 1
	fi
}

if [[ "$self_test" == true ]]; then
	self_test
	echo "TEMPL FRESH SELF-TEST: all three legs behave (github.com/a-h/templ from appshell/go.mod)"
	exit 0
fi

status=0
if ! templ_fresh "$root"; then
	status=1
fi
if ((status == 0)); then
	echo "TEMPL FRESH: every committed *_templ.go equals the pinned generator's output"
fi
exit "$status"
