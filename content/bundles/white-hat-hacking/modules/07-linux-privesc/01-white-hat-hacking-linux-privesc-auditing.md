---
kind: lesson
stable_key: white-hat-hacking/linux-privesc/auditing
course: white-hat-hacking
section: linux-privesc
section_title: 'Chapter 7: Linux Privilege Escalation Audits'
section_position: 7
title: Auditing a Linux Host
position: 1
estimated_minutes: 20
source:
  - CIS Ubuntu Linux Benchmark
  - Lynis security auditing tool documentation
  - sudoers(5), find(1), getcap(8) manual pages
---

## Enumeration commands every auditor runs

These are read-only checks you run on a host you are authorised to assess:

```bash
id; hostname; uname -a; cat /etc/os-release       # who, where, what kernel
sudo -l                                             # what this user may run via sudo
cat /etc/crontab; ls -l /etc/cron.* /var/spool/cron 2>/dev/null
find / -perm -4000 -type f 2>/dev/null              # SUID files
find / -perm -2000 -type f 2>/dev/null              # SGID files
getcap -r / 2>/dev/null                             # file capabilities
find / -writable -type f -not -path '/proc/*' 2>/dev/null | head   # world/user-writable files
ls -la /home/*/ ; cat ~/.bash_history               # history and dotfiles
grep -rIl 'password' /etc /var/www /opt 2>/dev/null # secrets in configs
ss -tlnp                                            # services listening only on localhost
```

Automated auditors gather the same data faster: **Lynis** (hardening audit
with a score), **LinPEAS** (pentest-focused enumeration that highlights
likely escalation paths). Run them only with permission; they are noisy.

```knowledge-check
{ "questions": [
  { "id": "whh-audit-cmds-q1", "type": "mcq",
    "prompt": "Which command lists the commands the current user may run as other users?",
    "options": [{"id":"a","text":"sudo -l"},{"id":"b","text":"id"},{"id":"c","text":"getcap -r /"},{"id":"d","text":"ss -tlnp"}],
    "correct": "a",
    "explanation": "sudo -l prints the matching sudoers rules for the current user." }
] }
```

## Reading what you found

- **Cron:** for each root job, check the owner and permissions of the
  script *and* of every directory in its path. If anyone but root can write
  any of them, that job is a finding.
- **Sudo rules:** a rule is only as narrow as the most powerful program in
  it. Wildcards (`/usr/bin/*`, `/opt/app/*.sh` in a writable folder) and
  general-purpose tools are findings. `NOPASSWD` makes them worse.
- **SUID list:** compare with a clean install of the same distribution. A
  language interpreter, editor or custom binary with SUID root is critical.
- **Secrets:** any credential you can read is a finding even if it doesn't
  give root, because it is usually reused elsewhere.

```knowledge-check
{ "questions": [
  { "id": "whh-audit-read-q1", "type": "mcq",
    "prompt": "The sudoers rule is 'deploy ALL=(root) NOPASSWD: /opt/deploy/*.sh' and /opt/deploy is writable by the deploy user. Why is this critical?",
    "options": [{"id":"a","text":"It is not; the rule names only .sh files"},{"id":"b","text":"The user can create or edit any .sh in that folder and run it as root, so the rule grants full root"},{"id":"c","text":"Because NOPASSWD is deprecated"},{"id":"d","text":"Because .sh files can't run as root"}],
    "correct": "b",
    "explanation": "A wildcard in a user-writable directory lets the user choose the code root runs." }
] }
```

## Hardening

- Everything root executes is owned by root and not writable by others
  (`chmod 755` or stricter, also on parent directories).
- Sudo: specific scripts that take no free-form arguments, reviewed in code;
  avoid `NOPASSWD` for humans; log sudo use centrally.
- Remove unneeded SUID bits (`chmod u-s`) and capabilities; baseline the list
  and alert on changes (AIDE, osquery, auditd).
- Keep secrets out of history (`HISTCONTROL=ignorespace`, credentials files
  with mode 600, or a secrets manager) and rotate anything that leaked.
- Patch the kernel; restrict who can log in at all (SSH keys, no shared
  accounts).
- Run services as dedicated unprivileged users, in containers without the
  docker socket, with systemd sandboxing (`NoNewPrivileges=yes`,
  `ProtectSystem=strict`).

```knowledge-check
{ "questions": [
  { "id": "whh-audit-harden-q1", "type": "mcq",
    "prompt": "A database password was found in a user's .bash_history. What is the complete fix?",
    "options": [{"id":"a","text":"Delete the line from history"},{"id":"b","text":"Delete the line, rotate the database password, and change how the user connects (credentials file with 600 permissions or a secrets manager)"},{"id":"c","text":"Disable bash history for everyone"},{"id":"d","text":"Make the history file hidden"}],
    "correct": "b",
    "explanation": "The secret is already exposed, so it must be rotated; the workflow must also change so it doesn't happen again." }
] }
```
