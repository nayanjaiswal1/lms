## Linux saboot kahan likhta hai

| Source | Isme kya hai |
|--------|--------------|
| `/var/log/auth.log` (Debian/Ubuntu), `/var/log/secure` (RHEL) | SSH logins, sudo, su, user changes |
| `journalctl -u ssh` | wahi, systemd ke journal se |
| `/var/log/syslog` | services, cron, kernel |
| `last`, `lastb`, `wtmp` | login history, failed logins |
| auditd (`/var/log/audit/audit.log`) | detailed syscall aur file-access auditing, agar enabled ho |
| `~/.bash_history` | commands (delete karna aasaan hai, to iska na hona bhi ek signal hai) |

Zaroori SSH lines:

```
Failed password for root from 203.0.113.77 port 51022 ssh2
Failed password for invalid user admin from ...          # user exist nahi karta
Accepted password for deploy from 203.0.113.77 ...       # password login kaamyaab
Accepted publickey for ravi from 10.0.1.12 ...           # key login
```

```knowledge-check
{"questions": [{"id": "bt-log-ssh-q1", "type": "mcq", "prompt": "Brute-force alert ke baad auth.log ki kaunsi line dhoondhna sabse zaroori hai?", "options": [{"id": "a", "text": "Attack karne wale IP se 'Accepted password' line"}, {"id": "b", "text": "'Invalid user admin' lines"}, {"id": "c", "text": "Session closed lines"}, {"id": "d", "text": "Cron entries"}], "correct": "a", "explanation": "Failures sirf koshishein hain; Accepted line ka matlab attacker andar aa gaya."}]}
```

## Analyst ka command-line toolkit

```bash
grep "Failed password" auth.log | grep -oE "from [0-9.]+" | sort | uniq -c | sort -rn | head
grep -E "Accepted (password|publickey)" auth.log
awk '{print $1, $2, $3}' auth.log | cut -c1-12 | uniq -c        # har minute ke events
grep -c "sudo:" auth.log
```

`sort | uniq -c | sort -rn` log analysis ka sabse kaam ka pattern hai: "X ke hisaab se gino,
sabse bada pehle". Ise ratt lo.

```knowledge-check
{"questions": [{"id": "bt-log-uniq-q1", "type": "mcq", "prompt": "'sort | uniq -c | sort -rn' kya deta hai?", "options": [{"id": "a", "text": "Har alag line uske count ke saath, sabse zyaada wali pehle"}, {"id": "b", "text": "Sirf unique lines, alphabetical order mein"}, {"id": "c", "text": "Random sample"}, {"id": "d", "text": "Line numbers"}], "correct": "a", "explanation": "uniq -c ko sorted input chahiye; aakhri sort count se rank karta hai."}]}
```
