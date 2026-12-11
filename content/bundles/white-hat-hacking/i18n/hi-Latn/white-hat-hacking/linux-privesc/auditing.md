## Enumeration commands jo har auditor chalata hai

Ye read-only checks hain jo tum us host pe chalate ho jise assess karne ki tumhe permission hai:

```bash
id; hostname; uname -a; cat /etc/os-release       # kaun, kahan, kaunsa kernel
sudo -l                                             # ye user sudo se kya chala sakta hai
cat /etc/crontab; ls -l /etc/cron.* /var/spool/cron 2>/dev/null
find / -perm -4000 -type f 2>/dev/null              # SUID files
find / -perm -2000 -type f 2>/dev/null              # SGID files
getcap -r / 2>/dev/null                             # file capabilities
find / -writable -type f -not -path '/proc/*' 2>/dev/null | head   # world/user-writable files
ls -la /home/*/ ; cat ~/.bash_history               # history aur dotfiles
grep -rIl 'password' /etc /var/www /opt 2>/dev/null # configs mein secrets
ss -tlnp                                            # sirf localhost pe sunne wali services
```

Automated auditors yahi data tezi se jama karte hain: **Lynis** (score ke saath hardening audit),
**LinPEAS** (pentest-focused enumeration jo likely escalation paths highlight karta hai). Inhe sirf
permission ke saath chalao; ye shor machate hain.

```knowledge-check
{"questions": [{"id": "whh-audit-cmds-q1", "type": "mcq", "prompt": "Kaunsi command wo commands list karti hai jo current user doosre users ki tarah chala sakta hai?", "options": [{"id": "a", "text": "sudo -l"}, {"id": "b", "text": "id"}, {"id": "c", "text": "getcap -r /"}, {"id": "d", "text": "ss -tlnp"}], "correct": "a", "explanation": "sudo -l current user ke matching sudoers rules print karta hai."}]}
```

## Jo mila use padhna

- **Cron:** har root job ke liye script ka owner aur permissions check karo *aur* uske path ki har
  directory ke bhi. Agar root ke alawa koi bhi inme se kuch likh sakta hai, wo job finding hai.
- **Sudo rules:** rule utna hi sankara hai jitna usme sabse powerful program. Wildcards
  (`/usr/bin/*`, writable folder mein `/opt/app/*.sh`) aur general-purpose tools findings hain.
  `NOPASSWD` unhe aur bura banata hai.
- **SUID list:** usi distribution ke saaf install se compare karo. SUID root wala language
  interpreter, editor ya custom binary critical hai.
- **Secrets:** jo bhi credential tum padh sakte ho wo finding hai chahe root na de, kyunki wo aksar
  kahin aur dohraaya jaata hai.

```knowledge-check
{"questions": [{"id": "whh-audit-read-q1", "type": "mcq", "prompt": "Sudoers rule 'deploy ALL=(root) NOPASSWD: /opt/deploy/*.sh' hai aur /opt/deploy deploy user likh sakta hai. Ye critical kyun hai?", "options": [{"id": "a", "text": "Nahi hai; rule sirf .sh files ka naam leta hai"}, {"id": "b", "text": "User us folder mein koi bhi .sh bana ya badal ke root ki tarah chala sakta hai, to rule poora root deta hai"}, {"id": "c", "text": "Kyunki NOPASSWD deprecated hai"}, {"id": "d", "text": "Kyunki .sh files root ki tarah nahi chal sakti"}], "correct": "b", "explanation": "User-writable directory mein wildcard user ko ye chunne deta hai ki root kaunsa code chalayega."}]}
```

## Hardening

- Root jo bhi chalata hai wo root-owned ho aur doosre use likh na sakein (`chmod 755` ya strict,
  parent directories pe bhi).
- Sudo: khaas scripts jo free-form arguments nahi lete, code mein review hue; insaanon ke liye
  `NOPASSWD` se bacho; sudo use centrally log karo.
- Faltu SUID bits (`chmod u-s`) aur capabilities hatao; list ka baseline banao aur badlaav pe alert
  karo (AIDE, osquery, auditd).
- Secrets ko history se bahar rakho (`HISTCONTROL=ignorespace`, mode 600 wali credentials files, ya
  secrets manager) aur jo leak hua use rotate karo.
- Kernel patch karo; restrict karo ki login kaun kar sakta hai (SSH keys, shared accounts nahi).
- Services ko dedicated unprivileged users se chalao, docker socket ke bina containers mein, systemd
  sandboxing ke saath (`NoNewPrivileges=yes`, `ProtectSystem=strict`).

```knowledge-check
{"questions": [{"id": "whh-audit-harden-q1", "type": "mcq", "prompt": "Ek user ki .bash_history mein database password mila. Poora fix kya hai?", "options": [{"id": "a", "text": "History se line delete karo"}, {"id": "b", "text": "Line delete karo, database password rotate karo, aur user ke connect karne ka tareeka badlo (600 permissions wali credentials file ya secrets manager)"}, {"id": "c", "text": "Sabke liye bash history band karo"}, {"id": "d", "text": "History file ko hidden bana do"}], "correct": "b", "explanation": "Secret pehle hi expose ho chuka hai, to use rotate karna zaroori hai; workflow bhi badalna chahiye taaki dobara na ho."}]}
```
