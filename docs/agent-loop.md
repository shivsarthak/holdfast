# Main-only Codex agent loop

This repo can run a supervised main-only implementation loop driven by GitHub
Issues and Codex CLI.

The loop is intentionally conservative:

- one issue at a time
- one verified commit per issue
- no branches
- no PRs
- stop on first failure
- never auto-pick issues gated by `needs-design-review`
- never pick issues whose `## Blocked by` references are still open

## Labels

The loop uses these labels:

- `ready-for-agent`: issue is eligible once dependencies are closed
- `agent-running`: harness has claimed the issue
- `agent-failed`: Codex or verification failed
- `agent-blocked`: known human/action blocker
- `agent-done`: issue was committed and pushed
- `needs-human`: human review/action required
- `needs-design-review`: human design gate; the loop skips these

The runner creates missing `agent-*` labels automatically.

## Dry run

Show the next eligible issue without running Codex:

```bash
python3 scripts/agent-loop.py --repo shivsarthak/holdfast --dry-run
```

For the current queue, the first real implementation issue should be `#2`.

## Run one issue

```bash
python3 scripts/agent-loop.py --repo shivsarthak/holdfast --max-tasks 1
```

The runner will:

1. checkout `main` and pull with `--ff-only`
2. require a clean worktree
3. claim the issue with `agent-running`
4. run `codex exec --sandbox workspace-write --json`
5. run verification commands inferred from the repo
6. make one commit on `main`
7. push `main`
8. move labels from `agent-running` to `agent-done`

## Watch progress

The runner prints timestamped state changes and appends the same status lines to
`.agent/agent-loop.log`. In another terminal:

```bash
tail -f .agent/agent-loop.log
```

Per-issue Codex details are written under `.agent/`, for example:

- `.agent/issue-2-codex-events.jsonl`
- `.agent/issue-2-codex-stderr.log`
- `.agent/issue-2-last-message.md`
- `.agent/issue-2-summary.md`

## Safer defaults

Use one task per run until the first few backend slices are stable. Later, a
larger batch can be run:

```bash
python3 scripts/agent-loop.py --repo shivsarthak/holdfast --max-tasks 3
```

If verification fails, the runner gives Codex the logs once by default. If the
second verification still fails, it labels the issue `agent-failed`, comments
with the failure summary, and stops.

## Codex permissions

The default Codex sandbox is `workspace-write`. Use `danger-full-access` only in
a disposable runner or VM:

```bash
python3 scripts/agent-loop.py --codex-sandbox danger-full-access
```

The harness, not Codex, performs GitHub and git publishing actions.
