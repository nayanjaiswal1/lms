---
kind: lesson
stable_key: 100-days/revision-18/lesson
course: 100-days-of-devops
section: revision-18
section_title: 'Revision & Test 18: days 86 to 90'
section_position: 108
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Revision 18: Scanning, secrets, policy and pod security (days 86 to 90)'
estimated_minutes: 15
source:
  - original
---

The first half of the DevSecOps block: find what is wrong, keep secrets out, and make the rules automatic. Skim the recap, redo any lab you found slow, then take the test.

## Day 86: Vulnerability scanning

- `trivy fs` reads dependency manifests and matches them with a vulnerability database (a snapshot, so scans repeat on a schedule). Findings have a CVE id, installed and fixed version, and a severity.
- Fix by upgrading to a fixed version and pinning it; `--ignore-unfixed` hides what nobody can fix yet; `--exit-code 1` makes the scan a pipeline gate. `trivy config` checks Dockerfiles and manifests for misconfiguration (root user, `latest` tag, `ADD`, no health check).

## Day 87: Secrets

- A secret in git history stays there after the next commit removes it. `gitleaks detect` scans the whole history; `--no-git` scans only files. Scanners recognise formats and miss ordinary-looking secrets, so review the files that leaked.
- Order of response: rotate and revoke first, limit damage, then purge history (`git filter-branch`, delete `refs/original`, expire the reflog, `gc --prune=now`) and tell everyone to re-clone. Keep secrets in the environment or a secrets manager, with `.env.example` and `.gitignore` for the real `.env`.

## Day 88: Dependencies and code

- SCA checks libraries, SAST checks your own code. A semgrep rule is a code-shaped pattern (`subprocess.$F(..., shell=True, ...)`); rules need tests with good and bad examples to stay precise.
- Fix the cause (no shell, safe loaders, strong hashes). Triage dependency findings: upgrade when a fix exists, and record the rest with a reason and an expiry date in the ignore file.

## Day 89: Policy as code

- Rego rules `deny contains msg if { ... }` evaluated by `conftest` against YAML. Undefined paths make a rule silently false, so cover every document shape (Deployment and Pod, containers and init containers).
- Test policies with `opa test`; good tests also fail on a policy that denies nothing, everything, or forgets a case. Put lists in data (`data.registries.allowed`) so policy logic stays fixed.

## Day 90: Pod security

- The restricted standard: non-root, no privilege escalation, `RuntimeDefault` seccomp, drop `ALL` capabilities, read-only root filesystem (plus an `emptyDir` for scratch), no host namespaces, `hostPath` or `hostPort`. Settings exist at pod and container level, and init containers count.
- Pod Security Admission is configured by namespace labels (`enforce`, `audit`, `warn`, with versions). NetworkPolicies are additive allow-lists: a default-deny plus small allow rules, and remember DNS when you deny egress.
