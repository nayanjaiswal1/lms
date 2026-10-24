---
kind: lesson
id_key: 100-days/day-04/lesson
course: 100-days-of-devops
section: day-04-permissions
section_title: "Day 4: Permissions, umask, special bits, ACLs"
section_position: 4
title: "Day 4: Control who can read, write and run"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-04
    mkdir -p "$D/team-drop" "$D/inbox" "$D/bin-audit"
    if [ ! -e "$D/.seeded" ]; then
      chmod 666 "$D/deploy.sh" "$D/secrets.env" "$D/public.html"; chmod 644 "$D/report.txt"
      chmod 755 "$D/team-drop" "$D/inbox"
      for n in backup-tool net-probe log-rotate disk-check mount-helper pw-change; do
        printf '#!/bin/sh\necho %s\n' "$n" > "$D/bin-audit/$n"
        chmod 755 "$D/bin-audit/$n"
      done
      # two random files get the setuid bit; one decoy gets setgid only (different bit, must not be listed)
      names=(backup-tool net-probe log-rotate disk-check mount-helper pw-change)
      i=$((RANDOM % 6)); j=$(( (i + 1 + RANDOM % 5) % 6 )); k=$(( (j + 1) % 6 )); [ "$k" = "$i" ] && k=$(( (k + 1) % 6 ))
      chmod 4755 "$D/bin-audit/${names[$i]}" "$D/bin-audit/${names[$j]}"
      chmod 2755 "$D/bin-audit/${names[$k]}"
      touch "$D/.seeded"
    fi
  files:
  - path: day-04/deploy.sh
    content: |
      #!/bin/bash
      echo "deploying"
  - path: day-04/secrets.env
    content: |
      API_KEY=not-a-real-key
  - path: day-04/public.html
    content: |
      <h1>hello</h1>
  - path: day-04/report.txt
    content: |
      monthly report
  tasks:
  - id_key: set-modes
    title: Give each file the right mode
    points: 10
    is_stateful: true
    description: |
      In `/home/labuser/work/day-04/` three files start out world-writable, which is wrong for all of them. Fix them:

      - `deploy.sh`: owner can read, write and run; group can read and run; others get nothing
      - `secrets.env`: only the owner can read and write
      - `public.html`: owner can read and write; everyone else can only read
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-04
      [ "$(stat -c %a "$D/deploy.sh")" = 750 ] && [ "$(stat -c %a "$D/secrets.env")" = 600 ] && [ "$(stat -c %a "$D/public.html")" = 644 ]
    hint_context: |
      Hint 1: `chmod` takes either letters (`u+x`, `go-w`) or a three-digit number.
      Hint 2: read is 4, write is 2, execute is 1; add them up for each of owner, group, others.
      Hint 3: `chmod 750 deploy.sh; chmod 600 secrets.env; chmod 644 public.html`
    explanation_context: 'Each digit is the sum of read (4), write (2) and execute (1) for owner, group and others in that order, so 750 is rwxr-x---. Private files like secrets get 600 so other users on the machine cannot even read them.'
    solution_script: |
      cd /home/labuser/work/day-04
      chmod 750 deploy.sh; chmod 600 secrets.env; chmod 644 public.html
  - id_key: umask-script
    title: Make new files private with umask
    points: 15
    is_stateful: true
    description: |
      Write a script `/home/labuser/work/day-04/private-umask.sh` that sets a `umask` so that anything it creates is private to the owner, then creates a file `vault.txt` and a directory `vault.d` in the **current directory**. The checker runs it in an empty folder and expects `vault.txt` to be mode `600` and `vault.d` to be mode `700`. Do not use `chmod`.
    verification_script: |
      #!/bin/bash
      s=/home/labuser/work/day-04/private-umask.sh
      [ -f "$s" ] || exit 1
      grep -q umask "$s" || exit 1
      grep -qE '(^|[[:space:];&|])chmod[[:space:]]' "$s" && exit 1
      t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
      cd "$t" && (umask 022; bash "$s" >/dev/null 2>&1) || exit 1
      [ "$(stat -c %a vault.txt)" = 600 ] && [ "$(stat -c %a vault.d)" = 700 ]
    hint_context: |
      Hint 1: umask is a mask of permission bits to remove from new files, so you want it to remove everything for group and others.
      Hint 2: new files start from 666 and directories from 777; subtract the mask.
      Hint 3: `umask 077`, then `touch vault.txt` and `mkdir vault.d`.
    explanation_context: 'The umask clears bits from the default modes (666 for files, 777 for directories), so umask 077 turns them into 600 and 700. Setting it in the script, instead of fixing files afterwards, means there is never a moment when the secret file is readable by others.'
    solution_script: |
      cd /home/labuser/work/day-04
      printf '#!/bin/bash\numask 077\ntouch vault.txt\nmkdir vault.d\n' > private-umask.sh
  - id_key: setgid-sticky-dir
    title: Build a shared drop-box directory
    points: 15
    is_stateful: true
    description: |
      The directory `/home/labuser/work/day-04/team-drop` is meant for a team to share. Set its mode so that the owner has full access, the group can read, write and enter it, others have no access, new files inherit the directory's group (setgid), and users can only delete their own files (sticky bit).
    verification_script: |
      #!/bin/bash
      d=/home/labuser/work/day-04/team-drop
      [ -d "$d" ] || exit 1
      [ "$(stat -c %a "$d")" = 3770 ]
    hint_context: |
      Hint 1: the two special bits sit in a leading fourth digit: setuid is 4, setgid is 2, sticky is 1.
      Hint 2: setgid plus sticky is 3, followed by the normal three digits.
      Hint 3: `chmod 3770 team-drop` or `chmod u=rwx,g=rwx,o=,g+s,+t team-drop`
    explanation_context: 'Setgid on a directory makes new files take the directory group, so everyone on the team ends up with the same group ownership. The sticky bit stops one member from deleting or renaming another member`s files, which is how /tmp works.'
    solution_script: |
      chmod 3770 /home/labuser/work/day-04/team-drop
  - id_key: suid-audit
    title: Audit a folder for setuid files
    points: 15
    is_stateful: true
    description: |
      The folder `/home/labuser/work/day-04/bin-audit/` holds six small programs. Some of them have the **setuid** bit set, one has only **setgid**, the rest have neither. Write the file names (names only, one per line) of the setuid ones into `/home/labuser/work/day-04/suid.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-04
      [ -f "$D/suid.txt" ] || exit 1
      want=$(find "$D/bin-audit" -type f -perm -4000 -printf '%f\n' | sort)
      [ -n "$want" ] && [ "$want" = "$(grep . "$D/suid.txt" | xargs -n1 basename | sort)" ]
    hint_context: |
      Hint 1: in `ls -l`, setuid shows as an `s` in the owner execute position; setgid shows in the group position.
      Hint 2: `find` can test for a permission bit with `-perm`.
      Hint 3: `find bin-audit -type f -perm -4000 -printf '%f\n' > suid.txt`
    explanation_context: 'A setuid program runs with its owner`s rights instead of the caller`s, which is how `passwd` can edit the shadow file. That makes each setuid binary an attack surface, so security audits start by listing them with `find / -perm -4000`.'
    solution_script: |
      cd /home/labuser/work/day-04
      find bin-audit -type f -perm -4000 -printf '%f\n' > suid.txt
  - id_key: acl-entries
    title: Grant access to one extra user with ACLs
    points: 20
    is_stateful: true
    description: |
      Normal permissions cannot say "also let one specific user in". Use ACLs on the account `www-data`:

      1. Give `www-data` **read-only** access to `report.txt`.
      2. Give `www-data` read and write access by default to anything created in `inbox/` (a default ACL), without changing the file mode bits of `report.txt` for others.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-04
      getfacl -p "$D/report.txt" 2>/dev/null | grep -qx 'user:www-data:r--' || exit 1
      getfacl -p "$D/inbox" 2>/dev/null | grep -qx 'default:user:www-data:rw-' || exit 1
      [ "$(stat -c %A "$D/report.txt" | cut -c8-10)" = "r--" ] || exit 1
      f="$D/inbox/.acl-probe-$$"; touch "$f"
      r=$(getfacl -p "$f" 2>/dev/null | grep -c '^user:www-data:rw-$')
      rm -f "$f"
      [ "$r" -eq 1 ]
    hint_context: |
      Hint 1: the commands are `setfacl` to change and `getfacl` to read; `-m` modifies an entry.
      Hint 2: an entry looks like `u:USER:perms`; put `d:` in front to make it a default entry on a directory.
      Hint 3: `setfacl -m u:www-data:r report.txt` and `setfacl -m d:u:www-data:rw inbox`
    explanation_context: 'An ACL adds entries for specific users or groups on top of owner/group/others. A default ACL on a directory is copied to every new file inside it, so the extra access does not have to be reapplied. A `+` at the end of the mode in `ls -l` shows that a file has an ACL.'
    solution_script: |
      cd /home/labuser/work/day-04
      setfacl -m u:www-data:r report.txt
      setfacl -m d:u:www-data:rw inbox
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
