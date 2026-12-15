# Status-report judge pipeline: resolve section f before a report is archived

**Charter (2026-12-05/06, manager session):** a status report is archivable when
every item of its `## f)` section carries an inline verdict that a reader can
check: done with evidence, rejected with a source, or routed to the living row
that owns it. Sections a to e and g stay as written (they record what happened);
section f is the forward-looking list, so it is the only section that needs a
disposition. `docs-gates archive` cannot do this today: it counts every section f
item, struck or not, as open (`len(docsfreshness.ExtractItems(...))` in
`internal/docsarchive/docsarchive.go` of the docs-gates repo), so a fully struck
report is never its candidate and its banner would claim a green `audit-all`.

## Roles

| Role    | Who                                                      | Does                                                                                                     | Never does                                               |
| ------- | -------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Judge   | one read-only subagent per report chunk (about 17 items) | reads the report, the evidence pack, the next report and the living docs; writes one `verdicts.tsv`      | writes inside the repo, git writes, `rm`, `xargs`, `env` |
| Applier | `apply_verdicts.py` (the manager runs it)                | validates every verdict, then strikes the item in `annotate.go`'s prose shape                            | writes a verdict it cannot check                         |
| Manager | the session                                              | dispatches judges (at most four at once), lands harvest rows in `TODO_LIST.md`, runs the gates, archives | judges items itself while judges are available           |

## Steps for one report

```bash
# 0. tools live outside the repo (machine-local until the docs-gates repo ships the verbs):
#    ~/.local/share/go-appkit/docs-judge/ ; work dir: ~/.cache/go-appkit/docs-judge/
python3 "$TOOLS/strike_census.py" .                                   # which reports still have bare section f items
python3 "$TOOLS/mk_pack2.py" "$WORK/packs" docs/status/<report>.md    # evidence pack with hints
python3 "$TOOLS/mk_judge_prompt.py" docs/status/<report>.md 1 17      # prompt for items 1-17 (omit the range for all)
```

1. Dispatch the prompt: the subagent reads the prompt file first and follows
   it; one report chunk per prompt, a five-line report back.
2. Validate and apply (dry run first; the applier is atomic and prints every
   `PROBLEM`; fix the citation, never the verdict):

```bash
python3 "$TOOLS/apply_verdicts.py" docs/status/<report>.md "$WORK/judge/<chunk>/verdicts.tsv"
python3 "$TOOLS/apply_verdicts.py" docs/status/<report>.md "$WORK/judge/<chunk>/verdicts.tsv" --apply
docs-gates annotate . && docs-gates rows docs/status/<report>.md && dprint check docs/status/<report>.md
```

3. `HARVEST` verdicts are the manager's share: write one `TODO_LIST.md` row per
   open ask, pre-flight every candidate line, land it byte-exact, then strike the
   item with a `ROUTED` verdict that quotes the start of the row title:

```bash
docs-gates freshness . --pre-flight < candidates.txt          # must say SAFE; reword until it does
python3 "$TOOLS/insert_lines.py" TODO_LIST.md candidates.txt 1:<after-line>
python3 "$TOOLS/remap_citations.py" HEAD TODO_LIST.md todo-before.md docs/status/<touched reports>...
```

4. Archive when the census shows zero bare items:

```bash
python3 "$TOOLS/archive_reports.py" docs/status/<report>.md            # dry run: READY or PROBLEM per report
python3 "$TOOLS/archive_reports.py" docs/status/<report>.md --apply    # banner, git mv, index, links, line citations
docs-gates run . && ./scripts/check-status-index.sh
```

## Verdict grammar (`verdicts.tsv`: line, kind, value, note, TAB separated)

| Kind                 | Value                                                    | The applier checks                                                                        |
| -------------------- | -------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `DONE_HASH`          | one or more commit hashes                                | each hash resolves with `git cat-file`                                                    |
| `DONE_EV`            | what happened, then a `path:line` citation               | the path exists and the line is in range; a status report is cited by bare file name      |
| `ROUTED`             | `<living doc>:<line> "<5 to 12 words of the row title>"` | the quoted title is on an OPEN or PARTIAL row; the title locates the row when lines moved |
| `REJECTED`           | `WONT: <citation> <decision>` or `NOTDO: ...`            | the cited path exists                                                                     |
| `SUPERSEDED`         | the successor path                                       | the path exists                                                                           |
| `MOOT`               | one sentence                                             | nothing                                                                                   |
| `HARVEST` / `UNSURE` | one sentence                                             | nothing is struck                                                                         |

A file in another checkout on this machine is cited as
`repo:<checkout>:<path>:<line>`; it is validated there and rendered without a
path-like token.

## Rules learned on 2026-12-05/06

- Evidence is a line the judge READ; commit messages carry nothing (the daemon
  writes them).
- The strongest evidence is the report's own close-out section and the next
  report's `a) Fully done` list; the pack's token matches are hints only.
- Two judges can read the same status differently: when a later verdict
  contradicts an older `AGENTS.md` status line (the server-seam refactor was
  "pending" four days after it shipped), the manager overrides with the
  stronger evidence and de-stales the line.
- `TODO_LIST.md` line numbers move with every landed row: the applier locates a
  `ROUTED` row by its quoted title, and `remap_citations.py` rewrites the
  citations this pipeline wrote (a line counts as ours when it carries a strike
  now and carried none at the baseline commit).
- A batch of harvest rows genericizes tokens: `--pre-flight` names every
  historical item that would flip to drift. On 2026-12-06 the flips were
  accepted deliberately because each sat in a report inside the same judge
  sweep; that is only legitimate while the sweep covers them.
- The archive banner prepends two lines, so `archive_reports.py` shifts every
  `<report>:<line>` citation in the repo by the banner height and re-points
  `docs/status/<name>` references.
- A prompt's list position is never a table's own number (2026-12-15): the
  pass generated for "items 15 to 27 of the unstruck list" of a table report
  was judged as the table's rows 15 to 27, which another pass had struck an
  hour earlier. The verdict file's first column is the report line; the
  manager prints each verdict beside the item's text (`verdict_items.py`)
  before every apply, and a pass whose lines are already struck is discarded.
- A `<living-doc>:<line>` citation of an applied strike goes stale whenever a
  row lands above it. The manager's `repoint_strikes.py` (2026-12-15) re-points
  every struck item from the cited line as it stood on the day of the strike
  (git history; `TODAY_SNAPSHOT=<dir>` for strikes judged the same day as the
  landing), and lists what it cannot resolve instead of guessing. It runs
  after every landing; its first two runs moved 562 citations.
