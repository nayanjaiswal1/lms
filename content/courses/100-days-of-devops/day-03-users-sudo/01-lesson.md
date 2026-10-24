---
kind: lesson
id_key: 100-days/day-03/lesson
course: 100-days-of-devops
section: day-03-users-sudo
section_title: "Day 3: Users, groups, sudo"
section_position: 3
title: "Day 3: Who can do what on a Linux box"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    mkdir -p /home/labuser/work/day-03/sudoers.d
  files:
  - path: day-03/etc-copy/passwd
    content: |
      root:x:0:0:root:/root:/bin/bash
      daemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin
      www-data:x:33:33:www-data:/var/www:/usr/sbin/nologin
      nobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin
      asha:x:1001:1001::/home/asha:/bin/bash
      ravi:x:1002:1002::/home/ravi:/bin/zsh
      meera:x:1003:1010::/home/meera:/bin/bash
      tom:x:1004:1004::/home/tom:/usr/sbin/nologin
      kiran:x:1005:1010::/home/kiran:/bin/bash
      backup-svc:x:998:998::/var/backups:/usr/sbin/nologin
  - path: day-03/etc-copy/group
    content: |
      root:x:0:
      sudo:x:27:asha
      asha:x:1001:
      ravi:x:1002:
      tom:x:1004:
      deploy:x:1010:ravi,tom
      ops:x:1020:asha,kiran
  tasks:
  - id_key: login-accounts
    title: Pick the human login accounts out of passwd
    points: 10
    is_stateful: true
    description: |
      The folder `/home/labuser/work/day-03/etc-copy/` has copies of `passwd` and `group` from an imaginary server (this sandbox cannot edit the real ones). In the copy of `passwd`, find the accounts that are meant for people: a UID of **1000 or higher** and a login shell that is **not** `nologin` or `false`. Write their names, one per line, sorted alphabetically, into `/home/labuser/work/day-03/login-users.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-03
      [ -f "$D/login-users.txt" ] || exit 1
      want=$(awk -F: '$3 >= 1000 && $7 !~ /(nologin|false)$/ && $1 != "nobody" {print $1}' "$D/etc-copy/passwd" | sort)
      [ -n "$want" ] && [ "$want" = "$(grep . "$D/login-users.txt" | tr -d ' ')" ]
    hint_context: |
      Hint 1: each passwd line has seven colon-separated fields: name, x, UID, GID, comment, home, shell.
      Hint 2: awk with `-F:` can test the UID field and the shell field in one condition.
      Hint 3: `awk -F: '$3 >= 1000 && $7 !~ /nologin|false/ && $1 != "nobody" {print $1}' etc-copy/passwd | sort > login-users.txt`
    explanation_context: 'System services get low UIDs and a `nologin` shell so nobody can open a terminal as them. The special account `nobody` has UID 65534, which is why it needs excluding by name here. UID 1000 and up is the usual range for people.'
    solution_script: |
      cd /home/labuser/work/day-03
      awk -F: '$3 >= 1000 && $7 !~ /(nologin|false)$/ && $1 != "nobody" {print $1}' etc-copy/passwd | sort > login-users.txt
  - id_key: group-members
    title: Find everyone who belongs to a group
    points: 15
    is_stateful: true
    description: |
      Using both copies in `etc-copy/`, list **every user who belongs to the group `deploy`**, whether the group is their primary group (GID in `passwd`) or they are listed as a member in `group`. Write the names, one per line, sorted, with no duplicates, into `/home/labuser/work/day-03/deploy-members.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-03
      [ -f "$D/deploy-members.txt" ] || exit 1
      gid=$(awk -F: '$1 == "deploy" {print $3}' "$D/etc-copy/group")
      { awk -F: -v g="$gid" '$4 == g {print $1}' "$D/etc-copy/passwd"
        awk -F: '$1 == "deploy" {print $4}' "$D/etc-copy/group" | tr ',' '\n'; } | grep . | sort -u > /tmp/.d03-want
      [ -s /tmp/.d03-want ] && [ "$(cat /tmp/.d03-want)" = "$(grep . "$D/deploy-members.txt" | tr -d ' ')" ]
      rc=$?; rm -f /tmp/.d03-want; exit $rc
    hint_context: |
      Hint 1: group membership is stored in two places; a user's main group is only in passwd.
      Hint 2: look up deploy's GID in `group`, then find passwd lines with that value in field 4, and add the names from field 4 of the deploy line in `group`.
      Hint 3: `{ awk -F: '$4 == 1010 {print $1}' etc-copy/passwd; echo ravi; echo tom; } | sort -u > deploy-members.txt` (or build the list with `tr ',' '\n'`).
    explanation_context: 'A user has one primary group (the GID in passwd) and any number of supplementary groups (the member list in group). The member list of a group does not include people whose primary group it is, so `getent group deploy` alone would miss meera and kiran.'
    solution_script: |
      cd /home/labuser/work/day-03
      { awk -F: '$4 == 1010 {print $1}' etc-copy/passwd; awk -F: '$1 == "deploy" {print $4}' etc-copy/group | tr ',' '\n'; } | sort -u > deploy-members.txt
  - id_key: useradd-script
    title: Write the command that creates a service account
    points: 20
    is_stateful: true
    description: |
      You cannot create real accounts in this sandbox, so you will write the command instead. Create an executable-by-bash script `/home/labuser/work/day-03/create-user.sh` that runs `useradd` to create a **system** account named `svc-backup` with home directory `/var/lib/svc-backup`, login shell `/usr/sbin/nologin`, and membership of the existing group `backup`. Call it as plain `useradd` (not by full path). The checker runs your script with a stand-in `useradd` that records the arguments.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-03
      [ -f "$D/create-user.sh" ] || exit 1
      t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
      printf '#!/bin/bash\nprintf "%%s\\n" "$@" > "$STUB_OUT"\n' > "$t/useradd"
      printf '#!/bin/bash\nexec "$@"\n' > "$t/sudo"
      chmod +x "$t/useradd" "$t/sudo"
      STUB_OUT="$t/args" PATH="$t:$PATH" bash "$D/create-user.sh" >/dev/null 2>&1 || exit 1
      [ -s "$t/args" ] || exit 1
      mapfile -t A < "$t/args"
      sys=0; home=; shell=; groups=; user=
      i=0
      while [ $i -lt ${#A[@]} ]; do
        a=${A[$i]}
        case $a in
          -r|--system|-rm|-mr) sys=1 ;;
          -m|-M|--create-home|--no-create-home) ;;
          -d|--home-dir) i=$((i+1)); home=${A[$i]} ;;
          --home-dir=*) home=${a#*=} ;;
          -s|--shell) i=$((i+1)); shell=${A[$i]} ;;
          --shell=*) shell=${a#*=} ;;
          -g|--gid|-G|--groups) i=$((i+1)); groups="$groups,${A[$i]}" ;;
          --gid=*|--groups=*) groups="$groups,${a#*=}" ;;
          -*) ;;
          *) user=$a ;;
        esac
        i=$((i+1))
      done
      [ "$sys" = 1 ] && [ "$home" = /var/lib/svc-backup ] && [ "$shell" = /usr/sbin/nologin ] \
        && [ "$user" = svc-backup ] && tr ',' '\n' <<<"$groups" | grep -qx backup
    hint_context: |
      Hint 1: `man useradd` lists the options; there is one for each thing the task asks for.
      Hint 2: `-r` system account, `-d` home directory, `-s` shell, `-G` extra groups; the user name goes last.
      Hint 3: `useradd -r -d /var/lib/svc-backup -s /usr/sbin/nologin -G backup svc-backup` inside a script that starts with `#!/bin/bash`.
    explanation_context: 'System accounts (`-r`) get a low UID and no ageing rules, and a `nologin` shell makes sure nobody can open an interactive session as the service. Writing the command into a script is how you would make account creation repeatable in provisioning code. On a real server this script would run as root or through sudo.'
    solution_script: |
      cd /home/labuser/work/day-03
      printf '#!/bin/bash\nuseradd -r -d /var/lib/svc-backup -s /usr/sbin/nologin -G backup svc-backup\n' > create-user.sh
  - id_key: sudoers-dropin
    title: Grant least-privilege sudo with a drop-in file
    points: 20
    is_stateful: true
    description: |
      Write a sudoers drop-in at `/home/labuser/work/day-03/sudoers.d/90-deploy` (the folder exists) that lets members of the group `deploy` run **only** `/usr/bin/systemctl restart myapp` as root **without a password**. It must contain exactly one rule, pass `visudo -cf`, and have the permissions sudo expects for drop-ins (read-only for owner and group, nothing for others).
    verification_script: |
      #!/bin/bash
      f=/home/labuser/work/day-03/sudoers.d/90-deploy
      [ -f "$f" ] || exit 1
      visudo -cf "$f" >/dev/null 2>&1 || exit 1
      [ "$(stat -c %a "$f")" = 440 ] || exit 1
      rules=$(grep -vE '^[[:space:]]*(#|$)' "$f")
      [ "$(grep -c . <<<"$rules")" -eq 1 ] || exit 1
      grep -qE '^%deploy[[:space:]]+ALL[[:space:]]*=[[:space:]]*(\((root|ALL|ALL:ALL|root:root)\)[[:space:]]*)?NOPASSWD:[[:space:]]*/usr/bin/systemctl restart myapp[[:space:]]*$' <<<"$rules"
    hint_context: |
      Hint 1: a rule reads: WHO WHERE=(AS-WHOM) TAGS: COMMANDS. A group name starts with a percent sign.
      Hint 2: the tag that skips the password prompt is `NOPASSWD:`; list the full command with its argument.
      Hint 3: `%deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart myapp`, then `chmod 440` on the file and check it with `visudo -cf`.
    explanation_context: 'Putting rules in `/etc/sudoers.d/` keeps changes small and removable, and `visudo -cf` checks syntax before a typo can lock you out of sudo. Naming the exact command with its argument is least privilege: the deploy group can restart one service and nothing else. sudo ignores drop-ins with loose permissions, so 0440 matters.'
    solution_script: |
      cd /home/labuser/work/day-03/sudoers.d
      rm -f 90-deploy
      echo '%deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart myapp' > 90-deploy
      chmod 440 90-deploy
---

On a shared server, every process runs as some user, and the user decides what files it can touch. Today you learn how accounts and groups are stored, how they are created, and how sudo hands out extra power in a controlled way.

The sandbox has no root access and no real account database you can change, so the lab works on **copies** of the account files and on files you write. Reading and writing these files is the same skill you use on a real machine.

## Accounts are lines in a file

Each user is one line in `/etc/passwd`, seven fields separated by colons:

```
asha:x:1001:1001::/home/asha:/bin/bash
name:pw:UID:GID:comment:home:shell
```

- The `x` means the password hash lives in `/etc/shadow`, which only root can read.
- **UID** is the real identity; the name is just a label. UID 0 is root.
- Low UIDs (under 1000) are system accounts for services. People normally start at 1000.
- A shell of `/usr/sbin/nologin` (or `/bin/false`) makes an account that can own files and run daemons but cannot log in.

```bash
id                              # your UID, GID and groups
getent passwd labuser           # look up one account, whatever source it comes from
awk -F: '{print $1, $3}' /etc/passwd
```

Prefer `getent` over reading the file directly: on servers that use LDAP or similar, accounts exist that are not in `/etc/passwd`, and `getent` finds them too.

[[lab-task:1]]

## Groups: primary and supplementary

Every user has exactly one **primary group**, the GID in their passwd line, which new files they create belong to. They can also join any number of **supplementary groups**, listed in the last field of `/etc/group`:

```
deploy:x:1010:ravi,tom
name:pw:GID:members
```

Note what that line does not say: it does not list people whose primary group is 1010. They belong to `deploy` through passwd. So "who is in the group" needs both files. Commands that do the work for you: `id -nG user` shows all groups for a user and `getent group deploy` shows the group line.

You give a user a group with `usermod -aG deploy ravi`. The `-a` matters: without it `usermod -G` replaces all supplementary groups. The change applies to new login sessions only.

[[lab-task:2]]

## Creating accounts with useradd

Administrators create accounts with `useradd` and change them with `usermod`; both need root. The options you will use most:

| Option | Effect |
|---|---|
| `-m` | create the home directory |
| `-r` | make a system account (low UID) |
| `-d DIR` | set the home directory |
| `-s SHELL` | set the login shell |
| `-G g1,g2` | add supplementary groups |
| `-g GROUP` | set the primary group |

```bash
useradd -m -s /bin/bash -G deploy maya        # a person
useradd -r -s /usr/sbin/nologin -d /var/lib/metrics metrics   # a service
passwd maya                                    # set a password
```

In real provisioning, these commands live in scripts or configuration management so a server can be rebuilt identically. Here you will write the script and the checker will examine the command it runs, which is a safe way to practise without root. Call `useradd` by name rather than `/usr/sbin/useradd` so tools and tests can substitute it.

[[lab-task:3]]

## sudo and the sudoers file

`sudo` runs one command as another user (root by default) after checking `/etc/sudoers`. It logs who ran what, which is why sudo beats sharing a root password.

A rule has four parts:

```
%deploy   ALL=(root)   NOPASSWD:   /usr/bin/systemctl restart myapp
WHO       WHERE=(AS)   TAGS:       COMMANDS
```

Good practice:

- Never edit `/etc/sudoers` with a plain editor. Use `visudo`, which refuses to save a file with a syntax error. Without that safety net a typo can leave nobody able to use sudo.
- Put your rules in a separate file under `/etc/sudoers.d/`, mode `0440`, and check any file with `visudo -cf FILE`.
- Grant the narrowest command that does the job. `ALL` as the command is root without the password prompt, and a command that opens a shell or editor (`vim`, `bash`) can be escaped into a full root shell.
- Check what you can do with `sudo -l`.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d03-q1", "type": "mcq",
    "prompt": "A service account has the shell /usr/sbin/nologin. What does that give you?",
    "options": [
      {"id": "a", "text": "The account can own files and run processes but cannot start an interactive login"},
      {"id": "b", "text": "The account cannot own any files"},
      {"id": "c", "text": "The account has no UID"},
      {"id": "d", "text": "The account may only use sudo"}
    ],
    "correct": "a",
    "explanation": "nologin only blocks interactive sessions. The account is still a normal identity for file ownership and services." },
  { "id": "d03-q2", "type": "mcq",
    "prompt": "You run `usermod -G ops asha` for a user who was already in groups sudo and docker. What is the result?",
    "options": [
      {"id": "a", "text": "asha is in sudo, docker and ops"},
      {"id": "b", "text": "asha is now only in ops (plus the primary group); sudo and docker were dropped"},
      {"id": "c", "text": "Nothing changes until reboot"},
      {"id": "d", "text": "The command is rejected because ops already exists"}
    ],
    "correct": "b",
    "explanation": "Without -a, -G replaces the supplementary list. Use `usermod -aG ops asha` to append." },
  { "id": "d03-q3", "type": "mcq",
    "prompt": "Why is `visudo` preferred over opening /etc/sudoers in a normal editor?",
    "options": [
      {"id": "a", "text": "It is faster to start"},
      {"id": "b", "text": "It locks the file and validates syntax before saving, so a typo cannot break sudo for everyone"},
      {"id": "c", "text": "It encrypts the file"},
      {"id": "d", "text": "Normal editors cannot open files owned by root"}
    ],
    "correct": "b",
    "explanation": "A syntax error in sudoers makes sudo refuse the whole file. visudo checks before it saves." }
] }
```
