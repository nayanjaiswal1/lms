---
kind: lesson
stable_key: 100-days/revision-2/lesson
course: 100-days-of-devops
section: revision-2
section_title: 'Revision & Test 2: days 6 to 10'
section_position: 12
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Revision 2: Services, scheduling, network, SSH, scripting (days 6 to 10)'
estimated_minutes: 15
source:
  - original
---

Five days of running things on a server in one page. Skim the recap, redo any lab you found slow, then take the test.

## Day 6: Services

- A unit file has `[Unit]`, `[Service]` and `[Install]`. `ExecStart` needs an absolute path and is not run through a shell.
- `Restart=on-failure` restarts after a non-zero exit or crash; `always` restarts after a clean exit too.
- `systemd-analyze verify FILE` prints nothing when clean, and warnings do not change its exit status.
- After editing: `systemctl daemon-reload`, then `enable --now`. Logs: `journalctl -u NAME`.

## Day 7: Scheduling

- Crontab fields: minute, hour, day of month, month, day of week. `*/N` steps, `-` ranges, `,` lists.
- Cron's environment is minimal (`PATH=/usr/bin:/bin`): use absolute paths and redirect output to a log.
- `flock -n LOCK cmd` stops a slow job overlapping itself. `at` is for one-off jobs; systemd timers can catch up missed runs.

## Day 8: Network tools

- `ip -br addr`, `ip route` (the `default` line is the way out), `ss -ltnp` (who listens where), `curl -s -o FILE -w '%{http_code}'`, `nc -z host port`, `dig +short name`.
- `127.0.0.1` is reachable only from the same host; `0.0.0.0` accepts on every interface.
- Refused = reachable host, nothing listening. Timeout = packets dropped or no route.

## Day 9: SSH

- Key pair: private key stays secret (mode 600), the public key goes into the server's `authorized_keys`. The host key is the server's own identity and lives in `known_hosts` on clients.
- `~/.ssh/config` `Host` blocks hold HostName, Port, User, IdentityFile. Keep host-key checking on (`accept-new`, not `no`).
- `ssh-agent` holds unlocked keys; `ssh-add -l` lists them. Test a server config with `sshd -t -f FILE`.

## Day 10: Bash scripting

- Quote every expansion. `${1:-default}` defaults, `${var:?msg}` aborts, `"$@"` passes all arguments.
- Exit status 0 is success, non-zero is failure; `&&` and `||` branch on it. Errors go to stderr.
- `set -euo pipefail` stops on errors, unset variables and failed pipeline stages. `trap '...' EXIT` cleans up.
