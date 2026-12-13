---
kind: lesson
stable_key: 100-days/revision-19/lesson
course: 100-days-of-devops
section: revision-19
section_title: 'Revision & Test 19: days 91 to 95'
section_position: 114
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Revision 19: Supply chain, hardening, triage, chaos and backups (days 91 to 95)'
estimated_minutes: 15
source:
  - original
---

The end of the DevSecOps block and the start of reliability: prove where software came from, harden the host, find the cause of an incident from evidence, break things on purpose, and restore data. Skim the recap, redo any lab you found slow, then take the test.

## Day 91: Supply chain

- Signing proves who produced an artifact; verification must pin the expected key or identity, otherwise any signature passes. A digest (`sha256:...`) names exact content; a tag can move. Pin by digest.
- An SBOM lists what is inside an artifact. Sign it too, so it cannot be swapped.

## Day 92: Linux hardening and audit

- Audit permissions (world-writable files, setuid binaries, secrets with loose modes) with a script that reports and can be re-run. `sshd -T` shows the effective configuration, including `Match` blocks.
- Harden by removing capability: no root login, no password login for keys-only hosts, least-privilege modes. Re-audit after every change.

## Day 93: Incident triage

- Start from the symptom and the time it began. Compare "what changed" (deploys, config, load) with the first unusual line in the logs, then confirm with a second source (metrics, another log).
- Mitigate first when users are hurting (roll back, shed load), then find the root cause.

## Day 94: Chaos

- Kill things on purpose in a controlled way to prove recovery: a supervisor restarts the process, health checks notice, clients retry. An experiment has a steady state, a hypothesis, a small blast radius and an abort condition.

## Day 95: Backup and restore

- A backup you have never restored is a hope. Dump with `pg_dump`, restore into a fresh database, and verify with row counts and checksums, not just "no error".
- Know the difference between a logical dump (portable, slower) and physical or WAL-based backup (point in time recovery). Automate the restore test.
