# Upstream ask: projects-management-automation — the build gate hit a read-only Go cache for 35 hours and logged it as tree failures

**Status:** POSTED as a COMMENT on pma#358 on 2026-12-07 20:39Z: https://github.com/LarsArtmann/projects-management-automation/issues/358#issuecomment-7495452671. It carries the evidence delta only (the journal sample, the counts, the mount-namespace line, the unit settings, the environment passthrough); the owner approved the comment on 2026-12-06. The issue body below was never filed: pma#358 "build gate: cache write failure counts as a broken tree, held batch gets no timed retry" (opened 2026-12-05 21:11Z by another session) covers the ask and states the same source-level cause. Two corrections to the body below, verified on 2026-12-07: the gate lines at `8e196062` are `pma-daemon/buildgate.go:162-163` and `:172` (not 169-181), and the service was restarted again at 2026-12-06 19:25 (a redeploy; the instance active on 2026-12-07 started then). Found by the go-appkit manager session: that repository's last auto-commit was 2026-12-05 02:07 and 139 paths sat uncommitted while the daemon reported the tree as not building. The service was restarted 2026-12-06 13:46 and commits resumed.

## Issue body

```markdown
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; it rides a general go-ahead for a task list that named it, so the text itself is unread.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## What breaks

Between 2026-12-05 00:00 and 2026-12-06 11:00 the daemon logged 3,465 `build-gate: tree does not build, commit deferred` warnings across 190 projects. 768 of them, across 138 projects, carry `read-only file system` in the output tail (go-rating 247, google-domain-detector 65, dnsblockd 58, ai-meter 56, webphone 45, go-appkit 20); every commit behind them was held. The trees were fine where I checked one: go-appkit's full build, vet, test and lint loop was green at 2026-12-06 13:20 while the daemon had held its commit since 2026-12-05 02:07.

    Dec 06 04:13:18 evo-x2 pma[1047660]: WARN  build-gate: tree does not build, commit deferred (held, not discarded) component=service project=/home/lars/projects/go-appkit step="go build ./..." duration=114.712518ms streak=70 cooldown=4h0m0s output_tail="logger.go:7:2: open /home/lars/.cache/go-build/f9/f9f498b6378dacd9076acaa57bb430e6ef0521c81f0c7b108ec777676ab6b4f8-d: read-only file system"

`/proc/1047660/mountinfo` (the service, started 2026-12-04 22:21:43) showed the cache filesystem read-only while the host showed it read-write:

    58:3965 3963 8:17 / /mnt/buildcache ro,nosuid,noatime shared:3794 master:6161 - ext4 /dev/sdb1 rw,lazytime,commit=120,data=writeback

The unit runs `ProtectSystem=strict` with `ReadWritePaths=/mnt/buildcache /home/lars` and `GOCACHE=/mnt/buildcache/go-build`. The mount was re-established and the service restarted at 2026-12-06 13:46; since then the namespace shows `rw` and no `read-only file system` line appears. I did not determine how the mount turned read-only inside the old namespace.

## Source-level cause

`pma-daemon/buildgate.go:169-181` (commit `8e196062`, the commit the running binary is built from): every non-zero `go build` is reported as a per-project tree failure with a per-project streak and cooldown, and nothing looks at the compiler output:

    if output, ok := s.gate.runStep(ctx, projectPath, "build"); !ok {
        s.gate.markFailure(projectPath)
        ...
        Msg("build-gate: tree does not build, commit deferred (held, not discarded)")

`pma-daemon/buildgate.go:368` passes the service environment through, so one read-only cache is a fleet-wide condition that the journal records as hundreds of unrelated tree failures, and the cooldown (5m growing to 4h) hides it after the first lines.

## Proposal

- [ ] In the build gate, treat a cache that cannot be written as an environment failure, not a tree failure: when the output carries `read-only file system` (or a probe write into `GOCACHE` fails), log one fleet-level error instead of a warning per project.
- [ ] On that condition, leave the commit batches held and exit non-zero so `Restart=on-failure` gives the service a fresh mount namespace.
- [ ] Expose the state on the health endpoint (`PMA_HEALTH_LISTEN_ADDR`): `cache_read_only` with the failing path.
- [ ] In the unit or its README, record that `GOCACHE` on an autofs-managed mount under `ProtectSystem=strict` can arrive read-only, and name the check: `/proc/<pid>/mountinfo` for the cache path.

## To verify

Run the gate with `GOCACHE` on a read-only tmpfs in a test: one fleet-level error, a held batch, a non-zero exit; the journal carries no `tree does not build` line for it.

💘 Generated with Crush
```
