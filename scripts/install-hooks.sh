#!/usr/bin/env bash
# Install the tracked .githooks/ stack into THIS checkout (2026-12-04).
#
# Damage class: git runs a hook only when it sits in the effective hooks
# directory, which is core.hooksPath when that is set and .git/hooks
# otherwise. .githooks/pre-commit was written against a machine-wide
# `core.hooksPath=.githooks`. That setting is on no config scope today
# (verified 2026-12-04: `git config --list --show-origin --show-scope` carries
# no hooksPath line; SystemNix's git.nix never declared one), and a fresh
# checkout never has it. So the tracked guards ran on no commit and on no
# push while AGENTS.md called them live.
#
# What it does: for every hook in .githooks/ it writes a trampoline into the
# effective hooks directory that execs the tracked file. The tracked file
# stays the single source (a copy goes stale with its next edit), and git
# config is not touched.
#
#   ./scripts/install-hooks.sh              # install into this checkout (idempotent)
#   ./scripts/install-hooks.sh --check      # exit 1 when a tracked hook is inert
#   ./scripts/install-hooks.sh --uninstall  # remove the trampolines this wrote
#   ./scripts/install-hooks.sh --self-test  # the three modes in a scratch clone,
#                                           # a commit that fires a hook, and a
#                                           # master push that runs the claims
#                                           # guard: green on HEAD, red on a
#                                           # claim without a tag
#
# A trampoline replaces only what this script owns (an older trampoline) or
# the inert pre-commit stub that .git/hooks carried for the same reason; any
# other hook already in the directory is left alone and named.
#
# The pma daemon is unaffected either way: its unit pins core.hooksPath to an
# empty directory through GIT_CONFIG_* (SystemNix,
# modules/nixos/services/projects-management-automation.nix), so a daemon
# commit runs no hook. The guards bind interactive commits and pushes.
#
# Exit codes: 0 as expected · 1 a tracked hook is inert (check) or could not
# be installed · 2 usage.

# shellcheck shell=bash

set -euo pipefail

usage() {
	echo "usage: $0 [--check | --uninstall | --self-test]   (default: install the .githooks/ stack into this checkout)"
}

mode=install
if (($# > 1)); then
	usage >&2
	exit 2
fi
case "${1:-}" in
"") ;;
--check | --uninstall | --self-test) mode="${1#--}" ;;
-h | --help)
	usage
	exit 0
	;;
*)
	usage >&2
	exit 2
	;;
esac

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
tracked_dir="$root/.githooks"
marker="trampoline installed by scripts/install-hooks.sh"

# The directory git runs hooks from, core.hooksPath honored.
effective_hooks_dir() {
	local path
	path="$(git rev-parse --git-path hooks)"
	if [[ "$path" != /* ]]; then
		path="$root/$path"
	fi
	printf '%s\n' "$path"
}

tracked_hooks() { # the names of the executable files in .githooks/
	local tracked
	for tracked in "$tracked_dir"/*; do
		if [[ -f "$tracked" && -x "$tracked" ]]; then
			printf '%s\n' "${tracked##*/}"
		fi
	done
}

owned() { # owned <file>: this script's trampoline, or the inert stub from before
	if grep -qF "$marker" "$1" 2>/dev/null; then
		return 0
	fi
	grep -q '^# INERT' "$1" 2>/dev/null && grep -qF '.githooks/' "$1" 2>/dev/null
}

is_active() { # is_active <hook name>: git will run THIS checkout's tracked hook
	local effective="$hooks_dir/$1" tracked="$tracked_dir/$1"
	if [[ ! -x "$effective" ]]; then
		return 1
	fi
	if [[ "$(readlink -f "$effective")" == "$(readlink -f "$tracked")" ]]; then
		return 0 # core.hooksPath points at .githooks
	fi
	# A trampoline of ours, and one that execs the tracked hook.
	grep -qF "$marker" "$effective" 2>/dev/null && grep -qF "/.githooks/$1\"" "$effective" 2>/dev/null
}

install_hooks() {
	local name effective
	local status=0
	while IFS= read -r name; do
		effective="$hooks_dir/$name"
		if [[ -e "$effective" && "$(readlink -f "$effective")" == "$(readlink -f "$tracked_dir/$name")" ]]; then
			echo "SKIP:  $name already runs from .githooks/ (core.hooksPath)"
			continue
		fi
		if [[ -e "$effective" ]] && ! owned "$effective"; then
			echo "FAIL: $effective exists and is neither this script's trampoline nor the inert stub: merge .githooks/$name into it by hand"
			status=1
			continue
		fi
		mkdir -p "$hooks_dir"
		cat >"$effective" <<EOF
#!/usr/bin/env bash
# $marker: exec the tracked hook, which stays the single source.
exec "\$(git rev-parse --show-toplevel)/.githooks/$name" "\$@"
EOF
		chmod +x "$effective"
		echo "INSTALLED: $effective -> .githooks/$name"
	done <<<"$(tracked_hooks)"
	check_hooks || status=1
	return "$status"
}

check_hooks() {
	local name total=0
	local inert=()
	while IFS= read -r name; do
		total=$((total + 1))
		is_active "$name" || inert+=("$name")
	done <<<"$(tracked_hooks)"
	if ((total == 0)); then
		echo "FAIL: $tracked_dir carries no executable hook"
		return 1
	fi
	if ((${#inert[@]} > 0)); then
		echo "FAIL: ${#inert[@]} of $total tracked hook(s) are INERT in this checkout: ${inert[*]} (effective hooks dir: $hooks_dir)"
		echo "Fix: ./scripts/install-hooks.sh   (or by hand, one git command this script does not run for you: git config --local core.hooksPath .githooks)"
		return 1
	fi
	echo "OK:   $total tracked hook(s) active in this checkout (effective hooks dir: $hooks_dir)"
}

uninstall_hooks() {
	local name effective
	while IFS= read -r name; do
		effective="$hooks_dir/$name"
		if [[ -f "$effective" ]] && grep -qF "$marker" "$effective"; then
			rm -f "$effective"
			echo "REMOVED: $effective"
		fi
	done <<<"$(tracked_hooks)"
}

if [[ "$mode" == self-test ]]; then
	scratch="$(mktemp -d /tmp/go-appkit-install-hooks-XXXXXX)"
	trap 'rm -rf "$scratch"' EXIT
	# The scratch clone sees NO global git config, so the verdicts do not
	# depend on whether this machine sets core.hooksPath.
	export GIT_CONFIG_GLOBAL=/dev/null
	git clone --quiet --shared "$root" "$scratch/repo" >&2
	repo="$scratch/repo"
	guard="$repo/scripts/install-hooks.sh"
	cp "$0" "$guard"
	ident=(-c user.name=self-test -c user.email=self-test@example.invalid -c commit.gpgSign=false)

	verdict() { # verdict <label> <want-exit> <installer args...>
		local label="$1" want="$2" got out
		shift 2
		if out="$(bash "$guard" "$@" 2>&1)"; then got=0; else got=$?; fi
		if [[ "$got" != "$want" ]]; then
			echo "self-test FAIL: $label: expected exit $want, got $got" >&2
			printf '%s\n' "$out" >&2
			return 1
		fi
		echo "self-test ok: $label (exit $got)"
	}
	require() { # require <label> <command...>: expects exit 0
		local label="$1" got
		shift
		if "$@"; then
			got=0
		else
			got=$?
		fi
		if ((got != 0)); then
			echo "self-test FAIL: $label (exit $got)" >&2
			return 1
		fi
		echo "self-test ok: $label"
	}

	# prepush_leg <label> <want-exit> <needle>: feeds the clone's installed
	# pre-push trampoline git's protocol line for its HEAD as master, and
	# passes only when the exit code matches and the output carries <needle>.
	prepush_leg() {
		local label="$1" want="$2" needle="$3" head origin_sha got out
		head="$(git -C "$repo" rev-parse HEAD)"
		origin_sha="$(git -C "$repo" rev-parse refs/remotes/origin/master)"
		# The tracked hook cd's to the toplevel of the cwd's repo, so the leg
		# runs from inside the clone; HOME stays in the scratch because the
		# hook appends to $HOME/.cache/go-appkit/who-pushed.log and this
		# machine's log must not learn about the test.
		if out="$(cd "$repo" && printf 'refs/heads/master %s refs/heads/master %s\n' "$head" "$origin_sha" | HOME="$scratch_home" bash "$repo/.git/hooks/pre-push" origin "$root" 2>&1)"; then
			got=0
		else
			got=$?
		fi
		if [[ "$got" != "$want" || "$out" != *"$needle"* ]]; then
			echo "self-test FAIL: $label: expected exit $want with '$needle' in the output, got exit $got" >&2
			printf '%s\n' "$out" >&2
			return 1
		fi
		echo "self-test ok: $label (exit $got)"
	}

	# The tracked post-commit hook leaves a state file after a commit it
	# ran for: that file is the proof that a hook actually fired.
	state="$repo/.git/head-advance.last"

	verdict "a fresh clone: the tracked hooks are inert" 1 --check
	git -C "$repo" "${ident[@]}" commit --quiet --allow-empty -m 'self-test: before the install'
	require "before the install a commit runs no hook" test ! -e "$state"

	verdict "install" 0
	verdict "every tracked hook is active" 0 --check
	verdict "a second install is idempotent" 0
	git -C "$repo" "${ident[@]}" commit --quiet --allow-empty -m 'self-test: after the install'
	require "after the install a commit runs the tracked post-commit hook" test -e "$state"

	# The pre-push legs drive the clone's installed trampoline by hand with
	# the protocol line git feeds a hook on a push. The green leg rides the
	# committed tree itself: it is red exactly when master carries a version
	# claim ahead of its tag, which is a finding about master, not about this
	# self-test.
	scratch_home="$scratch/home"
	mkdir -p "$scratch_home"
	prepush_leg "a master push of HEAD runs the claims guard: green" 0 'CLAIMS BEFORE PUSH: green'
	# The fixture commit may skip the clone's own hooks: the checks above
	# already proved they fire, and this one only needs a claim no tag backs.
	# v0.0.0 is chosen because no module of this repository will release it,
	# so the leg cannot turn green when the next real tag appears.
	printf '\nShipped through appshell **v0.0.0**\n' >>"$repo/FEATURES.md"
	git -C "$repo" -c core.hooksPath=/dev/null "${ident[@]}" commit --quiet -am 'self-test: a claim with no tag behind it'
	prepush_leg "a master push with a claim whose tag is on neither origin nor in the push: red" 1 'check-claims-before-push.sh FAILED'

	verdict "uninstall" 0 --uninstall
	verdict "the hooks are inert again" 1 --check
	verdict "an unknown argument" 2 --nonsense
	exit 0
fi

hooks_dir="$(effective_hooks_dir)"
case "$mode" in
install) install_hooks ;;
check) check_hooks ;;
uninstall) uninstall_hooks ;;
esac
