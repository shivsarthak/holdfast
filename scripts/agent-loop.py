#!/usr/bin/env python3
"""Main-only GitHub Issue -> Codex -> verify -> commit -> push loop."""

from __future__ import annotations

import argparse
import json
import os
import re
import shlex
import subprocess
import sys
import textwrap
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Iterable


ROOT = Path(__file__).resolve().parents[1]
AGENT_DIR = ROOT / ".agent"

STATE_LABELS = {
    "agent-running": ("FBCA04", "Claimed by the local Codex agent loop"),
    "agent-failed": ("D93F0B", "Agent or verification failed; human review needed"),
    "agent-blocked": ("B60205", "Agent cannot proceed without human action"),
    "agent-done": ("0E8A16", "Implemented by the local Codex agent loop"),
    "needs-human": ("5319E7", "Human review or input required"),
}

SKIP_LABELS = {
    "needs-design-review",
    "agent-running",
    "agent-blocked",
    "agent-failed",
    "agent-done",
}


@dataclass(frozen=True)
class Issue:
    number: int
    title: str
    body: str
    labels: set[str]
    url: str


@dataclass
class CommandResult:
    args: list[str]
    returncode: int
    stdout: str
    stderr: str


def run(
    args: list[str],
    *,
    cwd: Path = ROOT,
    check: bool = True,
    input_text: str | None = None,
    env: dict[str, str] | None = None,
) -> CommandResult:
    proc = subprocess.run(
        args,
        cwd=cwd,
        input=input_text,
        text=True,
        capture_output=True,
        env=env,
    )
    result = CommandResult(args, proc.returncode, proc.stdout, proc.stderr)
    if check and proc.returncode != 0:
        raise RuntimeError(format_command_failure(result))
    return result


def run_shell(command: str, *, cwd: Path = ROOT, check: bool = True) -> CommandResult:
    proc = subprocess.run(
        command,
        cwd=cwd,
        shell=True,
        text=True,
        capture_output=True,
    )
    result = CommandResult([command], proc.returncode, proc.stdout, proc.stderr)
    if check and proc.returncode != 0:
        raise RuntimeError(format_command_failure(result))
    return result


def stream_run(
    args: list[str],
    *,
    cwd: Path = ROOT,
    stdout_file: Path | None = None,
    stderr_file: Path | None = None,
) -> int:
    stdout_handle = stdout_file.open("w", encoding="utf-8") if stdout_file else None
    stderr_handle = stderr_file.open("w", encoding="utf-8") if stderr_file else None
    try:
        proc = subprocess.Popen(
            args,
            cwd=cwd,
            stdout=stdout_handle or subprocess.PIPE,
            stderr=stderr_handle or subprocess.PIPE,
            text=True,
        )
        if stdout_handle is None and proc.stdout is not None:
            for line in proc.stdout:
                print(line, end="")
        if stderr_handle is None and proc.stderr is not None:
            for line in proc.stderr:
                print(line, end="", file=sys.stderr)
        return proc.wait()
    finally:
        if stdout_handle:
            stdout_handle.close()
        if stderr_handle:
            stderr_handle.close()


def format_command_failure(result: CommandResult) -> str:
    command = shlex.join(result.args)
    return (
        f"Command failed ({result.returncode}): {command}\n"
        f"STDOUT:\n{result.stdout[-4000:]}\n"
        f"STDERR:\n{result.stderr[-4000:]}"
    )


def gh_json(args: list[str]) -> object:
    result = run(["gh", *args])
    return json.loads(result.stdout or "null")


def ensure_agent_labels(repo: str) -> None:
    raw_labels = run(["gh", "label", "list", "--repo", repo, "--limit", "200"]).stdout
    existing = {line.split("\t", 1)[0] for line in raw_labels.splitlines() if line.strip()}
    for label, (color, description) in STATE_LABELS.items():
        if label in existing:
            continue
        run(
            [
                "gh",
                "label",
                "create",
                label,
                "--repo",
                repo,
                "--color",
                color,
                "--description",
                description,
            ]
        )


def current_branch() -> str:
    return run(["git", "branch", "--show-current"]).stdout.strip()


def ensure_clean_main(remote: str, branch: str) -> None:
    if current_branch() != branch:
        run(["git", "checkout", branch])
    run(["git", "pull", "--ff-only", remote, branch])
    status = run(["git", "status", "--porcelain"]).stdout.strip()
    if status:
        raise RuntimeError(f"Worktree is not clean before starting:\n{status}")


def fetch_open_issues(repo: str) -> list[Issue]:
    data = gh_json(
        [
            "issue",
            "list",
            "--repo",
            repo,
            "--state",
            "open",
            "--limit",
            "200",
            "--json",
            "number,title,body,labels,url",
        ]
    )
    issues: list[Issue] = []
    for item in data:
        labels = {label["name"] for label in item.get("labels", [])}
        issues.append(
            Issue(
                number=int(item["number"]),
                title=item["title"],
                body=item.get("body") or "",
                labels=labels,
                url=item["url"],
            )
        )
    return issues


def blocked_by_numbers(body: str) -> set[int]:
    match = re.search(r"(?ims)^##\s+Blocked by\s*$([\s\S]*?)(?=^##\s+|\Z)", body)
    if not match:
        return set()
    section = match.group(1)
    if re.search(r"(?i)\bnone\b", section):
        return set()
    return {int(number) for number in re.findall(r"#(\d+)", section)}


def has_task_shape(issue: Issue) -> bool:
    return (
        re.search(r"(?im)^##\s+What to build\s*$", issue.body) is not None
        and re.search(r"(?im)^##\s+Acceptance criteria\s*$", issue.body) is not None
    )


def eligible_issue(issues: Iterable[Issue]) -> Issue | None:
    open_numbers = {issue.number for issue in issues}
    candidates: list[Issue] = []
    for issue in issues:
        if "ready-for-agent" not in issue.labels:
            continue
        if issue.labels & SKIP_LABELS:
            continue
        if not has_task_shape(issue):
            continue
        blockers = blocked_by_numbers(issue.body)
        if blockers & open_numbers:
            continue
        candidates.append(issue)
    return min(candidates, key=lambda issue: issue.number, default=None)


def label_issue(repo: str, issue: Issue, *, add: list[str] = [], remove: list[str] = []) -> None:
    cmd = ["gh", "issue", "edit", str(issue.number), "--repo", repo]
    for label in add:
        cmd.extend(["--add-label", label])
    for label in remove:
        cmd.extend(["--remove-label", label])
    run(cmd)


def comment_issue(repo: str, issue: Issue, body: str) -> None:
    run(["gh", "issue", "comment", str(issue.number), "--repo", repo, "--body", body])


def slugify(text: str) -> str:
    slug = re.sub(r"[^a-zA-Z0-9]+", "-", text.lower()).strip("-")
    return slug[:72] or "issue"


def build_prompt(issue: Issue) -> str:
    return textwrap.dedent(
        f"""
        You are implementing GitHub issue #{issue.number}.

        Title:
        {issue.title}

        URL:
        {issue.url}

        Body:
        {issue.body}

        Repository instructions:
        - Read AGENTS.md, CONTEXT.md, and docs/adr/*.md before implementing.
        - Implement only GitHub issue #{issue.number}.
        - Do not implement blocked, downstream, or adjacent issues.
        - Satisfy the acceptance criteria with focused tests.
        - Run relevant verification commands if available.
        - Do not create branches.
        - Do not commit, push, close issues, or edit GitHub labels.

        Final response must include:
        - files changed
        - verification commands run
        - acceptance criteria satisfied
        - any remaining risk or blocker
        """
    ).strip()


def build_repair_prompt(issue: Issue, verification_log: str) -> str:
    return textwrap.dedent(
        f"""
        Continue work on GitHub issue #{issue.number}: {issue.title}

        The harness verification failed. Fix the smallest set of problems needed
        to satisfy the issue acceptance criteria and make verification pass.

        Do not create branches. Do not commit, push, close issues, or edit labels.

        Verification log:
        {verification_log[-12000:]}
        """
    ).strip()


def run_codex(issue: Issue, args: argparse.Namespace, *, repair_log: str | None = None) -> int:
    AGENT_DIR.mkdir(exist_ok=True)
    prompt = build_repair_prompt(issue, repair_log) if repair_log else build_prompt(issue)
    prompt_file = AGENT_DIR / f"issue-{issue.number}-prompt.md"
    events_file = AGENT_DIR / f"issue-{issue.number}-codex-events.jsonl"
    last_message_file = AGENT_DIR / f"issue-{issue.number}-last-message.md"
    stderr_file = AGENT_DIR / f"issue-{issue.number}-codex-stderr.log"
    prompt_file.write_text(prompt, encoding="utf-8")

    cmd = [
        "codex",
        "exec",
        "--cd",
        str(ROOT),
        "--sandbox",
        args.codex_sandbox,
        "--json",
        "-o",
        str(last_message_file),
    ]
    if args.codex_model:
        cmd.extend(["--model", args.codex_model])
    if args.codex_profile:
        cmd.extend(["--profile", args.codex_profile])
    if repair_log:
        cmd.extend(["resume", "--last", prompt])
    else:
        cmd.append(prompt)

    print(f"Running Codex for issue #{issue.number}...")
    return stream_run(cmd, stdout_file=events_file, stderr_file=stderr_file)


def file_exists(*names: str) -> bool:
    return any((ROOT / name).exists() for name in names)


def verification_commands(extra: list[str]) -> list[str]:
    commands: list[str] = []
    if (ROOT / "go.mod").exists():
        commands.append("go test ./...")
        commands.append("CGO_ENABLED=0 go build ./...")
    if file_exists("package.json"):
        package = json.loads((ROOT / "package.json").read_text(encoding="utf-8"))
        scripts = package.get("scripts", {})
        if "check" in scripts:
            commands.append("npm run check")
        if "lint" in scripts:
            commands.append("npm run lint")
        if "test" in scripts:
            commands.append("npm test")
        if "build" in scripts:
            commands.append("npm run build")
    commands.extend(extra)
    return commands


def run_verification(extra: list[str]) -> tuple[bool, str]:
    commands = verification_commands(extra)
    if not commands:
        return False, "No verification commands were available after Codex ran."

    chunks: list[str] = []
    for command in commands:
        print(f"Verifying: {command}")
        result = run_shell(command, check=False)
        chunks.append(f"$ {command}\n")
        if result.stdout:
            chunks.append(result.stdout)
        if result.stderr:
            chunks.append(result.stderr)
        chunks.append(f"\n[exit {result.returncode}]\n\n")
        if result.returncode != 0:
            return False, "".join(chunks)
    return True, "".join(chunks)


def has_worktree_changes() -> bool:
    return bool(run(["git", "status", "--porcelain"]).stdout.strip())


def commit_and_push(issue: Issue, remote: str, branch: str) -> None:
    run(["git", "add", "-A"])
    if not has_worktree_changes():
        raise RuntimeError("No changes to commit after verification.")
    message = f"{issue.title}\n\nCloses #{issue.number}"
    run(["git", "commit", "-m", message])
    run(["git", "push", remote, branch])


def close_issue(repo: str, issue: Issue) -> None:
    run(["gh", "issue", "close", str(issue.number), "--repo", repo, "--comment", "Implemented and pushed to main by the local Codex agent loop."])


def write_run_summary(issue: Issue, verification_log: str, status: str) -> None:
    AGENT_DIR.mkdir(exist_ok=True)
    summary = textwrap.dedent(
        f"""
        # Agent loop run

        - status: {status}
        - issue: #{issue.number} {issue.title}
        - time: {datetime.now(timezone.utc).isoformat()}

        ## Verification

        ```text
        {verification_log[-20000:]}
        ```
        """
    ).strip()
    (AGENT_DIR / f"issue-{issue.number}-summary.md").write_text(summary + "\n", encoding="utf-8")


def task_once(args: argparse.Namespace) -> bool:
    if not args.dry_run:
        ensure_clean_main(args.remote, args.branch)
    issues = fetch_open_issues(args.repo)
    issue = eligible_issue(issues)
    if issue is None:
        print("No eligible issue found.")
        return False

    blockers = ", ".join(f"#{number}" for number in sorted(blocked_by_numbers(issue.body))) or "none"
    print(f"Next issue: #{issue.number} {issue.title}")
    print(f"Blocked by: {blockers}")

    if args.dry_run:
        return False

    label_issue(args.repo, issue, add=["agent-running"])
    try:
        code = run_codex(issue, args)
        if code != 0:
            raise RuntimeError(f"codex exec failed with exit code {code}")

        ok, verification_log = run_verification(args.verify)
        attempts = 0
        while not ok and attempts < args.repair_attempts:
            attempts += 1
            print(f"Verification failed; asking Codex for repair attempt {attempts}.")
            code = run_codex(issue, args, repair_log=verification_log)
            if code != 0:
                raise RuntimeError(f"codex repair failed with exit code {code}")
            ok, verification_log = run_verification(args.verify)

        if not ok:
            write_run_summary(issue, verification_log, "failed")
            comment_issue(
                args.repo,
                issue,
                "Agent verification failed and the loop stopped.\n\n"
                f"```text\n{verification_log[-6000:]}\n```",
            )
            label_issue(args.repo, issue, add=["agent-failed"], remove=["agent-running"])
            raise RuntimeError("Verification failed after repair attempts.")

        commit_and_push(issue, args.remote, args.branch)
        write_run_summary(issue, verification_log, "pushed")
        label_issue(args.repo, issue, add=["agent-done"], remove=["agent-running"])
        if args.close_issues:
            close_issue(args.repo, issue)
        return True
    except Exception as exc:
        try:
            label_issue(args.repo, issue, add=["agent-failed"], remove=["agent-running"])
        except Exception:
            pass
        raise exc


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", default="shivsarthak/cloud", help="GitHub owner/repo")
    parser.add_argument("--remote", default="origin", help="Git remote to pull/push")
    parser.add_argument("--branch", default="main", help="Main branch name")
    parser.add_argument("--max-tasks", type=int, default=1, help="Maximum issues to complete")
    parser.add_argument("--repair-attempts", type=int, default=1, help="Codex repair attempts after verification failure")
    parser.add_argument("--codex-sandbox", default="workspace-write", choices=["read-only", "workspace-write", "danger-full-access"])
    parser.add_argument("--codex-model", default="", help="Optional Codex model override")
    parser.add_argument("--codex-profile", default="", help="Optional Codex profile")
    parser.add_argument("--verify", action="append", default=[], help="Extra verification command; repeatable")
    parser.add_argument("--dry-run", action="store_true", help="Print next issue without modifying anything")
    parser.add_argument("--no-label-setup", action="store_true", help="Do not create missing agent labels")
    parser.add_argument("--close-issues", action="store_true", help="Close each issue after pushing main")
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    os.chdir(ROOT)
    if not args.no_label_setup and not args.dry_run:
        ensure_agent_labels(args.repo)

    completed = 0
    while completed < args.max_tasks:
        did_work = task_once(args)
        if not did_work:
            break
        completed += 1
    print(f"Completed {completed} task(s).")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except KeyboardInterrupt:
        print("Interrupted.", file=sys.stderr)
        raise SystemExit(130)
    except Exception as exc:
        print(f"agent-loop failed: {exc}", file=sys.stderr)
        raise SystemExit(1)
