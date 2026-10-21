"""Kind T — hidden tests, run with a hardened pytest.

params:
  paths:  [ "tests/symptom", "tests/test_x.py::test_y" ]   relative to the grader bundle
  args?:  extra pytest args (e.g. ["-k", "money"])
The runner ignores everything the workspace could use to tamper with it:
isolated interpreter (-I), no conftest, no cache provider, a grader-owned
config file, and rootdir/pythonpath pinned by the grader.

A pass needs positive evidence: pytest's exit code 0 alone is not trusted
(student-importable code can exit the interpreter with status 0 before any
test runs), so the run must also leave a grader-owned junit report showing at
least one test that actually passed and none failed or errored.

ponytail: the report is written by pytest inside the student-uid process, so
code that deliberately forges the report file could still fake it; closing that
needs the student's code to run under a different uid than the grader.
"""
from __future__ import annotations

import os
import secrets
import subprocess
import xml.etree.ElementTree as ET
from typing import Any

from .common import Context, ProbeFailure

KIND = "T"


RC_NO_EVIDENCE = 5  # pytest's own "no tests collected" exit code


def junit_passed(path: str) -> bool:
    """True iff the junit report at path shows >=1 passed test and no failures
    or errors. A missing or unparsable report is not evidence of a pass."""
    try:
        root = ET.parse(path).getroot()
    except (OSError, ET.ParseError):
        return False
    suites = [root] if root.tag == "testsuite" else list(root.iter("testsuite"))
    tests = failed = skipped = 0
    for suite in suites:
        try:
            tests += int(suite.get("tests", "0"))
            failed += int(suite.get("failures", "0")) + int(suite.get("errors", "0"))
            skipped += int(suite.get("skipped", "0"))
        except ValueError:
            return False
    return failed == 0 and tests - skipped > 0


def pytest_command(ctx: Context, targets: list[str], extra: list[str] | None = None,
                   junit: str | None = None) -> list[str]:
    """Build the hardened pytest command (used by kind T and by grade tests)."""
    cfg = os.path.join(ctx.tmp_dir, "pytest.ini")
    if not os.path.exists(cfg):
        with open(cfg, "w", encoding="utf-8") as f:
            f.write("[pytest]\n")
    return [
        "python3", "-I", "-m", "pytest",
        "--noconftest", "-p", "no:cacheprovider",
        "-c", cfg, f"--rootdir={ctx.tmp_dir}",
        "-o", f"pythonpath={ctx.workdir}",
        "-q", "-x", "--no-header",
        *([f"--junitxml={junit}"] if junit else []),
        *(extra or []),
        *targets,
    ]


def run_pytest(ctx: Context, targets: list[str], extra: list[str] | None = None,
               cwd: str | None = None, timeout: int = 60) -> int:
    env = dict(os.environ)
    env.update(ctx.env)
    junit = os.path.join(ctx.tmp_dir, f"junit-{secrets.token_hex(8)}.xml")
    try:
        proc = subprocess.run(pytest_command(ctx, targets, extra, junit), cwd=cwd or ctx.workdir, env=env,
                              capture_output=True, text=True, timeout=timeout, check=False)
    except subprocess.TimeoutExpired:
        return 124
    if proc.returncode == 0 and not junit_passed(junit):
        return RC_NO_EVIDENCE
    return proc.returncode


def resolve_targets(ctx: Context, paths: list[str]) -> list[str]:
    """Map grader-relative paths to absolute ones, refusing escapes."""
    root = os.path.realpath(ctx.grader_dir)
    out: list[str] = []
    for p in paths:
        file_part = p.split("::", 1)[0]
        real = os.path.realpath(os.path.join(root, file_part))
        if not (real == root or real.startswith(root + os.sep)):
            raise ProbeFailure("")
        out.append(os.path.join(root, p))
    return out


def run(ctx: Context, name: str, params: dict[str, Any]) -> None:
    rc = run_pytest(ctx, resolve_targets(ctx, params["paths"]), params.get("args"),
                    timeout=int(params.get("timeout", 60)))
    if rc != 0:
        raise ProbeFailure("")
