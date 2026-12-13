---
kind: lesson
stable_key: 100-days/day-04/lesson
course: 100-days-of-devops
section: day-04-permissions
section_title: 'Day 4: Permissions, umask, special bits, ACLs'
section_position: 4
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 4: Control who can read, write and run'
estimated_minutes: 50
source:
  - original
---

Linux decides every file access with a small set of bits. Misread them and you either lock out your own application or leave a secret open to the whole machine. This lesson goes from the basic nine bits to the special three, and then to ACLs, which handle the cases the basic bits cannot.

## Reading and setting permission bits

`ls -l` shows a file's mode in ten characters:

```
-rwxr-x---  1 labuser labuser  38 Oct 12 10:00 deploy.sh
```

The first character is the type (`-` file, `d` directory, `l` link). The next nine are three groups of `rwx` for the **owner**, the **group** and **others**. Access is checked in that order and the first class that matches you wins.

| Bit | On a file | On a directory |
|---|---|---|
| r (4) | read contents | list names |
| w (2) | change contents | create, delete, rename entries |
| x (1) | run as a program | enter it (`cd`) and reach what is inside |

Notice that deleting a file depends on the **directory's** write bit, not the file's.

`chmod` changes bits. Numeric form sets everything at once (`chmod 640 f` is `rw-r-----`); symbolic form adjusts part of it (`chmod g+w f`, `chmod o-rwx f`, `chmod u+x script.sh`). `chown user:group file` changes ownership and normally needs root.

[[lab-task:1]]

## umask: the default for new files

New files do not start at 777. The shell creates files from 666 and directories from 777, then removes the bits named in the **umask**. Most systems default to `022`, which gives files 644 and directories 755.

```bash
umask            # show it (e.g. 0022)
umask 077        # new files 600, new directories 700
touch a; mkdir b; ls -ld a b
```

It applies to the current shell and its children only. Set it in a script when the script writes sensitive files, so they are never briefly readable by others.

[[lab-task:2]]

## setuid, setgid and the sticky bit

Three extra bits live in a fourth leading digit: setuid 4, setgid 2, sticky 1.

- **setuid** on an executable file makes it run as the file's owner. `passwd` uses this to update a file you could not otherwise write. It shows as `s` in the owner execute slot (`-rwsr-xr-x`).
- **setgid** on a file does the same for the group. On a **directory** it makes new files inherit the directory's group instead of the creator's primary group, which is what you want for team folders.
- **sticky** on a directory means a file there can be removed or renamed only by its owner, the directory owner or root. `/tmp` is mode `1777` for this reason.

A capital `S` or `T` means the special bit is set but the underlying execute bit is not, which is usually a mistake.

[[lab-task:3]]

Because setuid programs run with someone else's power, a bug in one is a privilege-escalation route. Security reviews therefore list them:

```bash
find / -xdev -type f -perm -4000 2>/dev/null     # every setuid file
```

[[lab-task:4]]

## ACLs: permissions for named users

Owner/group/others cannot express "the web server may read this report, but nobody else outside the group". Access Control Lists add entries for specific users and groups.

```bash
setfacl -m u:www-data:r report.txt       # add a user entry
setfacl -m g:auditors:rx /srv/data       # add a group entry
setfacl -m d:u:www-data:rw inbox         # default entry: inherited by new files
getfacl report.txt                       # read the full list
setfacl -x u:www-data report.txt         # remove one entry
setfacl -b report.txt                    # remove all ACL entries
```

An ACL also has a **mask**, the most that named users and the group can get. If it is narrower than an entry, `getfacl` marks the entry `#effective:` with what really applies. A `+` after the mode in `ls -l` tells you a file carries an ACL.

[[lab-task:5]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d04-q1", "type": "mcq",
    "prompt": "A directory is mode 755 owned by root, and a file inside it is mode 666 owned by you. Can you delete that file?",
    "options": [
      {"id": "a", "text": "Yes, because you own the file and it is writable"},
      {"id": "b", "text": "No, because deleting needs write permission on the directory, which you lack"},
      {"id": "c", "text": "Yes, but only with sudo rm"},
      {"id": "d", "text": "No, because the file is writable by everyone"}
    ],
    "correct": "b",
    "explanation": "Removing a name is a change to the directory, so the directory's write bit decides it. The file's own bits only control its contents." },
  { "id": "d04-q2", "type": "mcq",
    "prompt": "With a umask of 027, what mode does a newly created directory get?",
    "options": [
      {"id": "a", "text": "750"},
      {"id": "b", "text": "640"},
      {"id": "c", "text": "027"},
      {"id": "d", "text": "777"}
    ],
    "correct": "a",
    "explanation": "Directories start at 777; removing 027 leaves 750. A new regular file would be 640 because files start at 666." },
  { "id": "d04-q3", "type": "mcq",
    "prompt": "Why is a root-owned setuid program a security concern?",
    "options": [
      {"id": "a", "text": "It runs with root rights whoever starts it, so a flaw in it can give an attacker root"},
      {"id": "b", "text": "It cannot be deleted"},
      {"id": "c", "text": "It makes the whole directory world-writable"},
      {"id": "d", "text": "It runs slower than normal programs"}
    ],
    "correct": "a",
    "explanation": "The kernel swaps the effective user to the file owner, so anything exploitable inside the program runs as that owner." }
] }
```
