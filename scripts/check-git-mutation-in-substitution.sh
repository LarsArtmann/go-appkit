#!/usr/bin/env bash
# Git-mutation-in-substitution guard (2026-11-06 to 2026-12-04 incident).
#
# WHAT: a line-based text scan of this repo's shell and workflow files for a
# MUTATING git invocation that sits inside a command substitution: `$(...)`
# or backticks whose opener appears at or before the `git` word, and whose
# subcommand is push commit tag reset checkout restore clean rm mv branch
# config remote worktree stash rebase merge pull add update-ref symbolic-ref
# notes filter-branch replace am cherry-pick revert. A read-only FIRST form
# passes: branch with any option but -d -D -m -M -c -C -u --delete --move
# --copy --set-upstream-to --unset-upstream --edit-description (a bare name
# still creates the branch); config --get --get-all --get-regexp
# --get-urlmatch --list -l --name-only --show-origin --show-scope, or a bare
# key without a value directly followed by the end of the command (`git
# config core.hooksPath)` reads, `git config k v` writes); stash list and
# show; remote -v --verbose show get-url; worktree list; tag -l and --list
# (-d deletes).
#
# WHY: for 27 days scripts/check-gosum-canonical.sh carried a pushing hint as
# a command substitution. The history, in three commits:
#   025c5c538 (2026-11-06 23:27:45 +0100) introduced it, line 113, with
#   BACKTICKS inside the double-quoted echo (a backtick pair is a command
#   substitution too):
#     echo "          deferred until publish: run this guard AFTER `git push origin master $stuck_tag`"
#   cd1b2e914 (2026-11-07 01:12:33 +0100) only rewrote the backticks into the
#   $(...) form, still line 113, still a substitution.
#   5350edd5b (2026-12-04 13:22:57 +0100) made it single-quoted text, line 118.
# The line number 115 in the incident notes is the working-tree position
# before the fix, after a comment had been added above the line.
# The author meant to PRINT a hint. The shell ran the substitution instead, so
# every run of the pre-tag gate pushed master and the release tag to origin.
# AGENTS.md: "A guard that prints a command holds it as text". A mutating
# git command inside a command substitution must stay at zero hits.
#
# FLAGGED: any non-comment line that has a substitution opener (`$(` or a
# backtick) at or before a mutating git invocation. Comment lines (first
# non-blank characters `#`) are never flagged.
# NOT FLAGGED: read-only subcommands (rev-parse ls-remote fetch describe log
# show diff status for-each-ref ...), the read-only first forms of the
# mutating subcommands listed above, and a mutating git call on a line that
# has no substitution opener (one cross-line exception, see LIMITS).
#
# LIMITS: the scan is line based and does not parse shell quoting. One
# cross-line rule: when a line ends in an open `$(`, every following line
# (comments included) is judged as if the opener stood at column 1, until
# the first line that starts with ) closes it; there is no bracket
# counting. Because quoting is not parsed: (1) a mutating git command
# quoted as text on a line that also holds a substitution opener is flagged
# (a grep pattern like '^git push'), (2) a mutating git call that follows a
# closed read-only substitution on the same line is flagged, and (3) a
# substitution opener that is not at the end of its line, with the command
# on a later line, is not seen. An intentional hit takes the
# `guard-allow: <reason>` comment.
#
# ALLOW an intentional case (a self-test that pushes into its own scratch
# origin, a fixture that holds the line as text): put a comment with the
# marker `guard-allow:` and a reason on the line itself (trailing comment)
# or on the nearest non-empty line above it. The line is then printed as a
# NOTE and not counted. `guard-allow:` with no reason is itself a finding.
#
# Scanned by default, from the repo root: scripts/*.sh, scripts/lib/*,
# .githooks/*, .github/workflows/*.yml and *.yaml. Missing directories are
# skipped silently. Optional positional paths replace the default set: a file
# is scanned as is whatever its name, a directory is scanned recursively but
# admits shell-like files only: *.sh *.bash *.zsh *.ksh *.bats *.yml *.yaml
# *.mk *.just, a file named justfile or Makefile, or an extension-less file
# whose first line starts with #! (.py, .md, .json, .go, .toml and the like
# are skipped; .git is excluded). Use that to sweep a sibling repository.
#
# The guard itself never mutates anything: its only git commands are the two
# read-only `git show` calls of the --self-test, and it writes nothing
# outside its own mktemp scratch directory.
#
#   ./scripts/check-git-mutation-in-substitution.sh                     # the guard (summary line only)
#   ./scripts/check-git-mutation-in-substitution.sh --verbose           # also print the NOTE lines
#   ./scripts/check-git-mutation-in-substitution.sh path/to/dir         # another tree
#   ./scripts/check-git-mutation-in-substitution.sh --self-test         # fixtures + born-red proof
#
# Exit codes: 0 green, 1 finding(s), 2 usage.

# shellcheck shell=bash
# SC2016: the fixtures and the awk program below MUST stay unexpanded text.
# shellcheck disable=SC2016

set -euo pipefail

usage() {
	echo "usage: $0 [--verbose] [--self-test] [<path>...]"
	echo "  fail when a mutating git command sits inside a command substitution"
	echo "  --verbose     also print the NOTE lines of lines allowed by guard-allow"
	echo "  --self-test   run the fixture suite in a scratch directory"
	echo "  <path>...     files or directories to scan instead of the default set"
}

self_test=0
verbose=0
paths=()
while (($#)); do
	case "$1" in
	--self-test) self_test=1 ;;
	--verbose) verbose=1 ;;
	-h | --help)
		usage
		exit 0
		;;
	-*)
		usage >&2
		exit 2
		;;
	*)
		paths+=("$1")
		;;
	esac
	shift
done

root="$(cd "$(dirname "$0")/.." && pwd)"

# --- the scanner -------------------------------------------------------------
# Reads the given files line by line. Prints one line per finding and one NOTE
# per allowed line, then a final count line "## <findings> <files> <allowed>".
# The awk program is a literal (never awk -v: backslashes get eaten there).
scan_files() {
	local awk_prog
	awk_prog='
BEGIN {
	n = split("push commit tag reset checkout restore clean rm mv branch config remote worktree stash rebase merge pull add update-ref symbolic-ref notes filter-branch replace am cherry-pick revert", subs, " ")
	mut = ""
	for (i = 1; i <= n; i++) mut = mut (i > 1 ? "|" : "") subs[i]
	git_re = "(^|[^[:alnum:]_-])git(([[:space:]]+-C[[:space:]]+[^[:space:]]+)|([[:space:]]+-c[[:space:]]+[^[:space:]=]+=[^[:space:]]+))*[[:space:]]+(" mut ")([^[:alnum:]_-]|$)"
	findings = 0
	files = 0
	allowed = 0
	prev = ""
	open_subst = 0
}
function trimmed(text,   t) {
	t = text
	gsub(/^[[:space:]]+|[[:space:]]+$/, "", t)
	if (length(t) > 160) t = substr(t, 1, 160)
	return t
}
# Read-only exemption table, decided by the FIRST whitespace-delimited token
# after the subcommand (its first argument). "area" is the text that follows
# the matched "git [<global opts>] <subcommand>"; the match already consumed
# the blank or punctuation right behind the subcommand word, so area starts
# at the first argument. Returns 1 for a read-only form, 0 for a mutating
# one. No first argument at all keeps the old behaviour: flagged.
function read_only(word, area,   a, tok, term) {
	a = area
	sub(/^[[:space:]]+/, "", a)
	if (a == "") return 0
	tok = a
	sub(/[[:space:]].*$/, "", tok)
	# a closing paren, quote or command separator of the surrounding shell can
	# be glued to the token; compare the argument, not that shell syntax (the
	# single quote is added via sprintf, a literal one cannot appear in this
	# program text, which is a single-quoted shell string)
	term = "[)\"`;&|}" sprintf("%c", 39) "]+$"
	sub(term, "", tok)
	if (word == "branch") {
		# a bare name creates the branch; of the options only the mutating ones
		# flag (--show-current --list -a -r -v -vv --merged --no-merged
		# --contains --points-at ... are readers)
		if (tok !~ /^-/) return 0
		return !(tok ~ /^-[dDmMcCu]$/ || tok ~ /^--(delete|move|copy|set-upstream-to|unset-upstream|edit-description)$/)
	}
	if (word == "config") {
		# the reading options
		if (tok ~ /^(--get|--get-all|--get-regexp|--get-urlmatch|--list|--name-only|--show-origin|--show-scope)$/) return 1
		if (tok == "-l") return 1
		# a bare key without a value that is directly followed by the end of
		# the command ( ) ` ; && || | or end of line) reads the key; every
		# other form writes (--add --unset --replace-all --rename-section
		# --remove-section --edit, name value, name=value)
		if (a ~ /^[[:alnum:]_.][[:alnum:]_.-]*([[:space:]]*$|[[:space:]]*[)`;|&])/) return 1
		return 0
	}
	if (word == "stash") {
		# list and show read; a bare stash pushes
		return tok == "list" || tok == "show"
	}
	if (word == "remote") {
		return tok == "-v" || tok == "--verbose" || tok == "show" || tok == "get-url"
	}
	if (word == "worktree") {
		return tok == "list"
	}
	if (word == "tag") {
		# -l and --list list tags, everything else mutates (-d deletes)
		return tok == "-l" || tok == "--list"
	}
	return 0
}
# Is there a mutating git invocation at or after column "opener" of "line"?
# Read-only first forms (the table in read_only above) do not count.
function mutation(line, opener,   s, from, start, gpos, rest, word, m) {
	from = 1
	s = substr(line, from)
	while (match(s, git_re)) {
		start = from + RSTART - 1
		m = substr(s, RSTART, RLENGTH)
		gpos = start + (substr(m, 1, 1) == "g" ? 0 : 1)
		rest = substr(line, start + RLENGTH)
		word = m
		sub(/[^[:alnum:]_-]*$/, "", word)
		sub(/.*[[:space:]]/, "", word)
		if (gpos >= opener && !read_only(word, rest))
			return 1
		from = gpos + 3
		s = substr(line, from)
	}
	return 0
}
FNR == 1 { prev = ""; files++; open_subst = 0 }
/^[[:space:]]*$/ { next }
/^[[:space:]]*#/ { prev = $0; next }
{
	line = $0
	hit = 0
	if (open_subst && line ~ /^[[:space:]]*\)/) {
		# the substitution closes on this line; the line itself goes through
		# the normal per-line scan below
		open_subst = 0
	}
	if (open_subst && mutation(line, 1)) {
		# an opener ended the previous line: judge this line (comment lines
		# included) as if the opener stood at column 1
		hit = 1
	}
	if (!open_subst && line ~ /^[[:space:]]*#/) {
		prev = $0
		next
	}
	if (!open_subst && line ~ /\$\([[:space:]]*$/) {
		# the opener sits at the end of the line and its command follows on
		# the next lines; kept simple, no bracket counting: the first line
		# that starts with ) closes it again
		open_subst = 1
	}
	if (!hit && (!match(line, /\$\(|`/) || !mutation(line, RSTART))) {
		prev = line
		next
	}
	if (line ~ /guard-allow:[[:space:]]*[^[:space:]]/ || prev ~ /guard-allow:[[:space:]]*[^[:space:]]/) {
		allowed++
		print "NOTE: " FILENAME ":" FNR " allowed by guard-allow: " trimmed(line)
	} else {
		findings++
		if (line ~ /guard-allow:[[:space:]]*$/ || prev ~ /guard-allow:[[:space:]]*$/) {
			print FILENAME ":" FNR ": guard-allow without a reason: " trimmed(line)
		} else {
			print FILENAME ":" FNR ": mutating git command inside a command substitution: " trimmed(line)
		}
	}
	prev = line
}
END { print "## " findings " " files " " allowed }
'
	if (($# == 0)); then
		echo "## 0 0 0"
		return 0
	fi
	awk "$awk_prog" "$@"
}

# --- file collection ---------------------------------------------------------
collect_defaults() {
	local f
	for f in scripts/*.sh scripts/lib/* .githooks/* .github/workflows/*.yml .github/workflows/*.yaml; do
		if [[ -f "$f" ]]; then
			printf '%s\n' "$f"
		fi
	done
}

# shell_like <file>: is a file admitted by the recursive directory scan?
# Admitted: known shell, YAML and make extensions, justfile/Makefile, and an
# extension-less file whose first line is a shebang. Skipped: everything
# else (.py, .md, .json, .go, .toml, ...).
shell_like() {
	local f="$1" first
	case "$f" in
	*.sh | *.bash | *.zsh | *.ksh | *.bats | *.yml | *.yaml | *.mk | *.just) return 0 ;;
	*/justfile | justfile | */Makefile | Makefile) return 0 ;;
	# any other extension: .py .md .json .go .toml ... are skipped
	*.*) return 1 ;;
	esac
	first="$(head -n 1 "$f" 2>/dev/null || true)"
	[[ "$first" == '#!'* ]]
}

collect_path() { # collect_path <file or directory>
	local p="$1" f
	if [[ -d "$p" ]]; then
		while IFS= read -r f; do
			# -I: a binary file (NUL byte) is not text and is skipped; this
			# must come first so binaries never reach the shebang check below
			if ! LC_ALL=C grep -Iq '' "$f" 2>/dev/null; then
				continue
			fi
			# directory mode admits shell-like files only (an explicit file
			# argument below is never filtered)
			if ! shell_like "$f"; then
				continue
			fi
			printf '%s\n' "$f"
		done < <(find "$p" -type f -not -path '*/.git/*' | sort)
	elif [[ -f "$p" ]]; then
		printf '%s\n' "$p"
	else
		echo "FAIL: no such file or directory: $p" >&2
		exit 2
	fi
}

# scan <path>... : fills out, n_find, n_files, n_allow
scan() {
	out="$(scan_files "$@")" || return 1
	last="${out##*$'\n'}"
	read -r n_find n_files n_allow _ <<<"${last#\#\# }"
}

# --- self-test ---------------------------------------------------------------
# shellcheck disable=SC2329
cleanup() {
	rm -rf "${scratch:-}"
}

scratch=""

selftest() {
	local fails=0 where
	scratch="$(mktemp -d /tmp/go-appkit-git-subst-XXXXXX)"
	trap cleanup EXIT
	local fx="$scratch/fixtures"
	mkdir -p "$fx/workflows"

	# put <file under $fx> <line>
	put() {
		printf '%s\n' "$2" >>"$fx/$1"
	}
	# check <n> <label> <want findings> <want allowed> <expected "file:line" or empty> <path>...
	check() {
		local n="$1" label="$2" want_f="$3" want_a="$4"
		where="$5"
		shift 5
		if ! scan "$@"; then
			echo "FAIL $n ($label): the scanner could not read the fixture"
			fails=$((fails + 1))
			return 0
		fi
		if [[ "$last" != "## $want_f $# $want_a" ]]; then
			echo "FAIL $n ($label): expected $want_f finding(s) / $want_a allowed in $# file(s), got: $last"
			printf '%s\n' "$out" | sed 's/^/      /'
			fails=$((fails + 1))
			return 0
		fi
		if [[ -n "$where" && "$out" != *"$where: "* && "$out" != *"NOTE: $where "* ]]; then
			echo "FAIL $n ($label): no verdict for $where"
			printf '%s\n' "$out" | sed 's/^/      /'
			fails=$((fails + 1))
			return 0
		fi
		echo "ok $n ($label)"
	}

	# (a) the historical line, verbatim
	# guard-allow: self-test fixture that holds the incident line as text
	put a.sh 'echo "push it manually AFTER $(git push origin master $stuck_tag) and re-run"'
	check 1 "historical line, verbatim" 1 0 "$fx/a.sh:1" "$fx/a.sh"

	# (b) the fixed form: the command is single-quoted text
	put b.sh "echo 'push it manually AFTER git push origin master \$stuck_tag and re-run'"
	check 2 "fixed form, single-quoted text" 0 0 "" "$fx/b.sh"

	# (c) the historical line inside a comment
	# guard-allow: self-test fixture that holds the incident line as text
	put c.sh '# echo "push it manually AFTER $(git push origin master $stuck_tag) and re-run"'
	check 3 "historical line in a comment" 0 0 "" "$fx/c.sh"

	# (d) read-only substitution
	put d.sh 'sha=$(git rev-parse HEAD)'
	check 4 "read-only rev-parse" 0 0 "" "$fx/d.sh"

	# (e) tag: -l and --list read-only, -d is a deletion
	put e.sh 'list=$(git tag -l "v*")'
	put e.sh 'list=$(git tag --list)'
	# guard-allow: self-test fixture that holds a tag deletion as text
	put e.sh 'gone=$(git tag -d v0.0.0)'
	check 5 "tag -l and --list pass, tag -d flagged" 1 0 "$fx/e.sh:3" "$fx/e.sh"

	# (f) allowed by a marker with a reason on the line above
	put f.sh '# guard-allow: self-test pushes into its own scratch origin'
	# guard-allow: self-test fixture that holds an allowed push as text
	put f.sh 'head=$(git push "$scratch_origin" HEAD)'
	check 6 "guard-allow with reason on the line above" 0 1 "$fx/f.sh:2" "$fx/f.sh"

	# (g) marker without a reason
	put g.sh '# guard-allow:'
	# guard-allow: self-test fixture that holds an unreasoned marker as text
	put g.sh 'out=$(git commit -m wip)'
	check 7 "guard-allow without a reason" 1 0 "$fx/g.sh:2" "$fx/g.sh"
	if [[ "$out" != *"guard-allow without a reason"* ]]; then
		echo "FAIL 7 (guard-allow without a reason): the verdict does not name the missing reason"
		fails=$((fails + 1))
	fi

	# (h) mutating git, but no substitution on the line
	put h.sh 'git push origin master'
	put h.sh 'echo done; git rebase main'
	put h.sh 'echo "push it AFTER git push origin master; then re-run"'
	check 8 "mutating git outside a substitution" 0 0 "" "$fx/h.sh"

	# (i) backtick substitution
	# guard-allow: self-test fixture that holds a backtick push as text
	put i.sh 'x=`git push origin master`'
	check 9 "backtick substitution" 1 0 "$fx/i.sh:1" "$fx/i.sh"

	# (j) global options before the subcommand
	# guard-allow: self-test fixture that holds a tag creation as text
	put j.sh 't=$(git -C "$dir" tag "$name")'
	# guard-allow: self-test fixture that holds a commit as text
	put j.sh 'c=$(git -c user.name=x -c core.hooksPath=/dev/null commit -m x)'
	put j.sh 'v=$(git -C "$dir" rev-parse HEAD)'
	# guard-allow: self-test fixture that holds a branch deletion as text
	put j.sh 'd=$(git -C "$dir" branch -D gone)'
	check 10 "git -C / -c before the subcommand" 3 0 "$fx/j.sh:2" "$fx/j.sh"

	# (k) YAML workflow file
	# guard-allow: self-test fixture that holds a workflow push as text
	put workflows/ci.yml 'run: echo "$(git push origin master)"'
	put workflows/ci.yml 'run: echo "$(git describe --tags)"'
	check 11 "workflow YAML" 1 0 "$fx/workflows/ci.yml:1" "$fx/workflows/ci.yml"

	# (13) directory argument: the shell-like files under it
	out="$(collect_path "$fx")"
	if [[ "$(wc -l <<<"$out")" -eq 11 && "$(grep -c 'workflows/ci.yml' <<<"$out")" -eq 1 ]]; then
		echo "ok 13 (directory argument collects the fixtures recursively)"
	else
		echo "FAIL 13 (directory argument): unexpected file list"
		printf '%s\n' "$out" | sed 's/^/      /'
		fails=$((fails + 1))
	fi

	# (m) the original form from 025c5c538, backticks inside a double-quoted
	# echo, embedded verbatim
	# guard-allow: self-test fixture that holds the incident line as text
	put m.sh 'echo "          deferred until publish: run this guard AFTER `git push origin master $stuck_tag`"'
	check 14 "original backtick form from 025c5c538, embedded" 1 0 "$fx/m.sh:1" "$fx/m.sh"

	# (n) branch: read-only first forms pass
	put n.sh 'cur=$(git branch --show-current)'
	put n.sh 'unmerged=$(git branch --no-merged origin/master)'
	put n.sh 'all=$(git branch -a -v -vv)'
	put n.sh 'merged=$(git branch --merged main)'
	put n.sh 'has=$(git branch --contains HEAD)'
	check 16 "branch read-only first forms pass" 0 0 "" "$fx/n.sh"

	# guard-allow: self-test fixture that holds a branch deletion as text
	put o.sh 'gone=$(git branch -D main)'
	# guard-allow: self-test fixture that holds a branch creation as text
	put o.sh 'made=$(git branch newbranch main)'
	check 17 "branch bare name and mutating options flag" 2 0 "$fx/o.sh:1" "$fx/o.sh"

	# (p) config: the reading options pass, and a bare key at the end of the
	# command reads
	put p.sh 'hp=$(git config --get core.hooksPath)'
	put p.sh 'x="$(git config core.hooksPath)"'
	put p.sh 'all=$(git config --list)'
	put p.sh 'org=$(git config --show-origin --get user.email)'
	check 18 "config read-only forms pass" 0 0 "" "$fx/p.sh"

	# guard-allow: self-test fixture that holds a config write as text
	put q.sh 'set=$(git config user.name x)'
	# guard-allow: self-test fixture that holds a config write as text
	put q.sh 'added=$(git config --add a b)'
	check 19 "config writes flag" 2 0 "$fx/q.sh:1" "$fx/q.sh"

	# (r) stash: list and show read, a bare stash and push mutate
	put r.sh 'got=$(git stash list)'
	put r.sh 'diff=$(git stash show)'
	# guard-allow: self-test fixture that holds a stash push as text
	put r.sh 'x=$(git stash)'
	# guard-allow: self-test fixture that holds a stash push as text
	put r.sh 'y=$(git stash push)'
	check 20 "stash list and show pass, bare stash and push flag" 2 0 "$fx/r.sh:3" "$fx/r.sh"

	# (s) remote: -v --verbose show get-url read, add mutates
	put s.sh 'v=$(git remote -v)'
	put s.sh 'vv=$(git remote --verbose)'
	put s.sh 'u=$(git remote get-url up)'
	put s.sh 'sh=$(git remote show up)'
	# guard-allow: self-test fixture that holds a remote creation as text
	put s.sh 'added=$(git remote add up url)'
	check 21 "remote read-only forms pass, add flags" 1 0 "$fx/s.sh:5" "$fx/s.sh"

	# (t) worktree: list reads, add mutates
	put t.sh 'l=$(git worktree list)'
	# guard-allow: self-test fixture that holds a worktree creation as text
	put t.sh 'a=$(git worktree add ../wt)'
	check 22 "worktree list passes, add flags" 1 0 "$fx/t.sh:2" "$fx/t.sh"

	# (u) tag: the exact pinned forms
	put u.sh "list=\$(git tag -l 'v*')"
	# guard-allow: self-test fixture that holds a tag deletion as text
	put u.sh 'del=$(git tag -d v1)'
	check 23 "tag -l passes, tag -d flags" 1 0 "$fx/u.sh:2" "$fx/u.sh"

	# (v) directory mode admits shell-like files only: the shebang file is
	# listed, the .py file is not, and an explicit file argument is never
	# filtered
	# guard-allow: self-test fixture that holds a docstring push as text
	put doc.py '"""Run `git push origin master` before testing."""'
	put hookfile '#!/bin/sh'
	# guard-allow: self-test fixture that holds a branch deletion as text
	put hookfile 'gone=$(git branch -D gone)'
	out="$(collect_path "$fx")"
	if [[ "$out" == *"$fx/hookfile"* && "$out" != *"$fx/doc.py"* ]] &&
		[[ "$(collect_path "$fx/doc.py")" == "$fx/doc.py" ]]; then
		echo "ok 24 (directory mode: shebang file in, .py out, explicit file always)"
	else
		echo "FAIL 24 (directory mode): unexpected file list"
		printf '%s\n' "$out" | sed 's/^/      /'
		fails=$((fails + 1))
	fi
	check 25 "explicit .py file argument is scanned" 1 0 "$fx/doc.py:1" "$fx/doc.py"
	check 26 "extension-less shebang file is scanned" 1 0 "$fx/hookfile:2" "$fx/hookfile"

	# (w) an opener at the end of a line with its command on the next line is
	# judged across the break
	# guard-allow: self-test fixture that holds a cross-line push as text
	put w.sh $'msg="$(\n    git push origin master\n)"'
	check 27 "opener at end of line, push on the next line" 1 0 "$fx/w.sh:2" "$fx/w.sh"

	# (x) the same shape with a read-only command is not flagged
	put x.sh $'msg="$(\n    git rev-parse HEAD\n)"'
	check 28 "opener at end of line, rev-parse on the next line" 0 0 "" "$fx/x.sh"

	# born_red <n> <commit> <label> <needle> : the real file as <commit> has it
	# must flag exactly one line, the one carrying <needle>. SKIP when the
	# commit is not in this clone.
	born_red() {
		local n="$1" commit="$2" label="$3" needle="$4" hist want
		hist="$scratch/history-$commit.sh"
		if ! hist_text="$(git -C "$root" show "$commit:scripts/check-gosum-canonical.sh" 2>/dev/null)"; then
			echo "SKIP $n (commit $commit not available)"
			return 0
		fi
		printf '%s\n' "$hist_text" >"$hist"
		want="$(grep -nF -- "$needle" "$hist" | cut -d: -f1)"
		check "$n" "born-red: $commit flags exactly the $label line (file line $want)" 1 0 "$hist:$want" "$hist"
	}

	# (l) born-red proof against the real history: the $(...) form of cd1b2e914
	# guard-allow: the needle is text passed to grep, never run
	born_red 12 cd1b2e914 '$(...) form' 'AFTER $(git push origin master'
	# (15) born-red proof: the backtick form that 025c5c538 introduced
	# guard-allow: the needle is text passed to grep, never run
	born_red 15 025c5c538 'backtick form' 'AFTER `git push origin master'

	if ((fails > 0)); then
		echo "self-test: $fails FAIL"
		return 1
	fi
	echo "self-test: all checks ok"
	return 0
}

if ((self_test)); then
	selftest
	exit $?
fi

files=()
if ((${#paths[@]} == 0)); then
	cd "$root"
	mapfile -t files < <(collect_defaults)
else
	for p in "${paths[@]}"; do
		while IFS= read -r f; do
			files+=("$f")
		done < <(collect_path "$p")
	done
fi

if ((${#files[@]} == 0)); then
	echo "no files to scan (0 file(s) scanned)"
	exit 0
fi

scan "${files[@]}"
if ((verbose)); then
	printf '%s\n' "$out" | sed '$d'
else
	printf '%s\n' "$out" | sed -e '$d' -e '/^NOTE: /d'
fi
if ((n_find > 0)); then
	echo "$n_find finding(s) in $n_files file(s) scanned"
	echo "Fix: a guard that prints a command holds it as text (single-quote it). If the command must run, take it out of the substitution; if the case is intentional, add '# guard-allow: <reason>' on the line or right above it."
	exit 1
fi
echo "no mutating git command inside a command substitution ($n_files file(s) scanned, $n_allow allowed by guard-allow)"
exit 0
