---
kind: lesson
stable_key: 100-days/day-03/lesson
course: 100-days-of-devops
section: day-03-users-sudo
section_title: 'Day 3: Users, groups, sudo'
section_position: 3
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 3: Who can do what on a Linux box'
estimated_minutes: 45
source:
  - original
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
