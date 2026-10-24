---
kind: lesson
id_key: 100-days/day-09/lesson
course: 100-days-of-devops
section: day-09-ssh
section_title: "Day 9: SSH keys, config and agent"
section_position: 10
title: "Day 9: Log in with keys, not passwords"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    mkdir -p /home/labuser/work/day-09
    chmod 700 /home/labuser/work/day-09
  files:
  - path: day-09/sshd_config
    content: |
      # A private sshd for this lab: loopback only, high port, no root needed.
      Port 2222
      ListenAddress 127.0.0.1
      HostKey /home/labuser/work/day-09/hostkey
      AuthorizedKeysFile /home/labuser/work/day-09/authorized_keys
      PidFile /home/labuser/work/day-09/sshd.pid
      PasswordAuthentication no
      KbdInteractiveAuthentication no
      UsePAM no
      StrictModes no
  tasks:
  - id_key: make-keypair
    title: Generate an SSH key pair
    points: 15
    is_stateful: true
    description: |
      Generate a new **ed25519** key pair with **no passphrase** (so the lab can log in unattended) at `/home/labuser/work/day-09/id_lab` (public key `id_lab.pub`). The private key must be readable only by you.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-09
      [ -s "$D/id_lab" ] && [ -s "$D/id_lab.pub" ] || exit 1
      [ "$(stat -c %a "$D/id_lab")" = 600 ] || exit 1
      ssh-keygen -l -f "$D/id_lab.pub" 2>/dev/null | grep -q 'ED25519' || exit 1
      a=$(ssh-keygen -y -P '' -f "$D/id_lab" 2>/dev/null | cut -d' ' -f1,2) || exit 1
      b=$(cut -d' ' -f1,2 "$D/id_lab.pub")
      [ -n "$a" ] && [ "$a" = "$b" ]
    hint_context: |
      Hint 1: `ssh-keygen` makes keys; `-t` chooses the type, `-f` the file, `-N` the passphrase.
      Hint 2: an empty passphrase is `-N ''`. The private key is written with mode 600 automatically.
      Hint 3: `ssh-keygen -t ed25519 -N '' -f /home/labuser/work/day-09/id_lab`
    explanation_context: 'A key pair is a private key you never share and a public key you can hand to anyone. ed25519 is the modern default: short, fast and strong. ssh refuses a private key that others can read, hence mode 600. The check re-derives the public half from your private key, so a file of random text cannot pass. In real life protect keys with a passphrase and an agent.'
    solution_script: |
      cd /home/labuser/work/day-09
      rm -f id_lab id_lab.pub
      ssh-keygen -q -t ed25519 -N '' -C day09 -f id_lab
  - id_key: prepare-server
    title: Create a host key and authorize your key
    points: 20
    is_stateful: true
    description: |
      The lab ships an `sshd_config` that runs a private SSH server on `127.0.0.1:2222`. Prepare what it needs: create the server **host key** `hostkey` (ed25519, no passphrase) in the same folder, and an `authorized_keys` file there that contains your public key, mode 600. `sshd -t -f sshd_config` must accept the setup.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-09
      [ -s "$D/id_lab.pub" ] && [ -s "$D/hostkey" ] && [ -s "$D/authorized_keys" ] || exit 1
      [ "$(stat -c %a "$D/hostkey")" = 600 ] || exit 1
      [ "$(stat -c %a "$D/authorized_keys")" = 600 ] || exit 1
      ssh-keygen -y -P '' -f "$D/hostkey" >/dev/null 2>&1 || exit 1
      pub=$(cut -d' ' -f1,2 "$D/id_lab.pub")
      grep -qxF -e "$pub" <(cut -d' ' -f1,2 "$D/authorized_keys") || exit 1
      [ "$(ssh-keygen -y -P '' -f "$D/hostkey" | cut -d' ' -f1,2)" != "$pub" ] || exit 1
      /usr/sbin/sshd -t -f "$D/sshd_config"
    hint_context: |
      Hint 1: the server needs its own identity (a host key) that is different from your login key.
      Hint 2: `authorized_keys` is simply a list of allowed public keys, one per line.
      Hint 3: `ssh-keygen -t ed25519 -N '' -f hostkey`, then `cp id_lab.pub authorized_keys && chmod 600 authorized_keys`
    explanation_context: 'The server proves who it is with its host key; you prove who you are with a key listed in authorized_keys. Mixing them up is a common mistake. On a real server the file is ~/.ssh/authorized_keys with ~/.ssh at mode 700. `sshd -t` is a config test that parses the file and loads the keys without starting anything, so run it before restarting a production sshd.'
    solution_script: |
      cd /home/labuser/work/day-09
      rm -f hostkey hostkey.pub
      ssh-keygen -q -t ed25519 -N '' -f hostkey
      cp id_lab.pub authorized_keys
      chmod 600 authorized_keys
  - id_key: login
    title: Start the server and log in
    points: 25
    is_stateful: true
    description: |
      Start the lab sshd with the config file (use the full path `/usr/sbin/sshd`) so it listens on `127.0.0.1:2222`. Then log in **to it as yourself with your key** and run a command. When you finish, a key-only login to `127.0.0.1` port 2222 must work.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-09
      out=""
      for _ in 1 2 3 4; do
        out=$(ssh -i "$D/id_lab" -p 2222 -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=no \
          -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 127.0.0.1 'id -un' 2>/dev/null) && break
        sleep 1
      done
      [ "$out" = labuser ]
    hint_context: |
      Hint 1: sshd must be started by its absolute path, and `-f` selects the config file.
      Hint 2: the client needs `-i` for the key and `-p` for the port, e.g. `ssh -i KEY -p 2222 127.0.0.1`.
      Hint 3: `/usr/sbin/sshd -f /home/labuser/work/day-09/sshd_config`, then `ssh -i id_lab -p 2222 127.0.0.1 hostname`. Answer yes to the host key prompt.
    explanation_context: 'The first connection shows the server`s host-key fingerprint and asks you to trust it; the answer is recorded in known_hosts and any later change triggers a loud warning, which protects you from impersonation. With PasswordAuthentication off, a key is the only way in. A successful login proves the whole chain: keys, permissions and config.'
    solution_script: |
      cd /home/labuser/work/day-09
      [ -s sshd.pid ] && kill -0 "$(cat sshd.pid)" 2>/dev/null || /usr/sbin/sshd -f /home/labuser/work/day-09/sshd_config >/dev/null 2>&1 </dev/null
      sleep 1
      ssh -i id_lab -p 2222 -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=/home/labuser/work/day-09/known_hosts 127.0.0.1 'id -un' >/dev/null
  - id_key: ssh-config
    title: Give the server a short name in an ssh config
    points: 20
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-09/ssh_config` with a `Host lab` entry so that `ssh -F /home/labuser/work/day-09/ssh_config lab` logs in with no other options. Set HostName, Port, User and IdentityFile, `IdentitiesOnly yes`, a `UserKnownHostsFile` inside the day folder, and keep host-key checking on: use `StrictHostKeyChecking accept-new`, never `no`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-09
      c=$D/ssh_config
      [ -s "$c" ] || exit 1
      grep -qiE '^[[:space:]]*Host[[:space:]]+lab[[:space:]]*$' "$c" || exit 1
      grep -qiE '^[[:space:]]*StrictHostKeyChecking[[:space:]]+(accept-new|yes)' "$c" || exit 1
      grep -qiE '^[[:space:]]*UserKnownHostsFile[[:space:]]+'"$D"'/' "$c" || exit 1
      ! grep -qiE '^[[:space:]]*StrictHostKeyChecking[[:space:]]+(no|off)' "$c" || exit 1
      out=$(ssh -F "$c" -o BatchMode=yes -o ConnectTimeout=5 lab 'echo connected-as-$(id -un)' 2>/dev/null) || exit 1
      [ "$out" = connected-as-labuser ]
    hint_context: |
      Hint 1: each block starts with `Host NAME` followed by indented `Key value` lines.
      Hint 2: the keys are HostName, Port, User, IdentityFile, IdentitiesOnly, UserKnownHostsFile, StrictHostKeyChecking.
      Hint 3: HostName 127.0.0.1, Port 2222, User labuser, IdentityFile /home/labuser/work/day-09/id_lab, UserKnownHostsFile /home/labuser/work/day-09/known_hosts
    explanation_context: 'An ssh config turns a long command into `ssh lab`, and the same file feeds scp, rsync and git. accept-new records a host you have never seen but refuses a host whose key changed; `no` disables that protection completely. Keep the real config in ~/.ssh/config, which is what ssh reads by default.'
    solution_script: |
      cat > /home/labuser/work/day-09/ssh_config <<'C'
      Host lab
          HostName 127.0.0.1
          Port 2222
          User labuser
          IdentityFile /home/labuser/work/day-09/id_lab
          IdentitiesOnly yes
          UserKnownHostsFile /home/labuser/work/day-09/known_hosts
          StrictHostKeyChecking accept-new
      C
  - id_key: agent-key
    title: Load your key into an ssh-agent
    points: 20
    is_stateful: true
    description: |
      Start an `ssh-agent` that listens on the socket `/home/labuser/work/day-09/agent.sock` and add your `id_lab` key to it. The agent must be running and `ssh-add -l` against that socket must list your key.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-09
      [ -S "$D/agent.sock" ] || exit 1
      fp=$(ssh-keygen -l -f "$D/id_lab.pub" | awk '{print $2}')
      [ -n "$fp" ] || exit 1
      SSH_AUTH_SOCK="$D/agent.sock" ssh-add -l 2>/dev/null | grep -qF "$fp"
    hint_context: |
      Hint 1: `ssh-agent -a SOCKET` starts an agent on a chosen socket and prints shell commands that set its environment variables.
      Hint 2: other tools find the agent through the `SSH_AUTH_SOCK` variable.
      Hint 3: `eval "$(ssh-agent -a /home/labuser/work/day-09/agent.sock)"` then `ssh-add /home/labuser/work/day-09/id_lab`
    explanation_context: 'An agent holds decrypted keys in memory so you type a passphrase once. Clients talk to it through the SSH_AUTH_SOCK socket, and `ssh -A` can forward it to a jump host (only do that to hosts you trust, since root there can use your agent). `ssh-add -l` lists loaded key fingerprints and `ssh-add -D` clears them.'
    solution_script: |
      D=/home/labuser/work/day-09
      SSH_AUTH_SOCK=$D/agent.sock ssh-add -l >/dev/null 2>&1 && rc=0 || rc=$?
      if [ "$rc" -eq 2 ]; then
        rm -f "$D/agent.sock"
        ssh-agent -a "$D/agent.sock" >/dev/null 2>&1 </dev/null
      fi
      SSH_AUTH_SOCK=$D/agent.sock ssh-add "$D/id_lab"
---

SSH is how you reach servers, run remote commands, copy files and even push to Git. Passwords can be guessed and phished; **key pairs** cannot, which is why every serious setup uses them. Today you will build the whole chain on one machine: key, server, login, shortcut, agent. The "server" is a private `sshd` on a high port on loopback, so nothing here needs root or the network.

## Key pairs

A key pair has two files: the **private key** (identity, secret, never leaves your machine) and the **public key** (safe to share, ends in `.pub`). The server only stores the public part, so someone who steals the server's data still cannot log in as you.

```bash
ssh-keygen -t ed25519 -C "alice@laptop"        # prompts for file and passphrase
ssh-keygen -t ed25519 -N '' -f ~/.ssh/ci_key   # no prompts, no passphrase (CI robots)
ssh-keygen -lf ~/.ssh/id_ed25519.pub           # fingerprint
ssh-keygen -y -f ~/.ssh/id_ed25519             # derive the public key from the private one
```

Use a passphrase for keys that live on people's laptops. ssh refuses to use a private key that other users can read, so it must be mode 600, and `~/.ssh` should be 700.

[[lab-task:1]]

## What the server needs

An SSH server has two kinds of key material:

- The **host key** is the server's own identity. Clients remember its fingerprint in `~/.ssh/known_hosts` and complain loudly if it ever changes.
- **authorized_keys** (in the target user's `~/.ssh/`) lists the public keys allowed to log in as that user, one per line. `ssh-copy-id user@host` appends yours for you.

The server's behaviour comes from `sshd_config`. Useful settings in real life: `PasswordAuthentication no`, `PermitRootLogin no`, `AllowUsers deploy`. Always check a change with `sshd -t -f FILE` before restarting the service, because a broken config can lock you out.

[[lab-task:2]]

## Connecting

```bash
ssh -i KEY -p 2222 user@host                # explicit key and port
ssh user@host 'df -h /'                     # run one command and return
scp -P 2222 -i KEY file user@host:/tmp/     # copy a file (note: capital -P)
ssh -L 8080:localhost:80 user@host          # forward a local port through the tunnel
ssh -J jump.example.com user@internal       # hop through a bastion
```

On first contact ssh shows the server's fingerprint. Compare it with a trusted source when you can; after you accept, it is stored. If it later changes you will see `REMOTE HOST IDENTIFICATION HAS CHANGED`: that means a rebuilt server or a possible attacker, so find out which before running `ssh-keygen -R host`. Debug a failed login with `ssh -v` (more `v` for more detail) and read the server side in its log.

[[lab-task:3]]

## The client config file

Typing `-i`, `-p` and `-o` every time does not scale. `~/.ssh/config` stores per-host defaults:

```
Host lab
    HostName 127.0.0.1
    Port 2222
    User labuser
    IdentityFile ~/.ssh/id_lab
    IdentitiesOnly yes

Host *.internal
    ProxyJump bastion
```

Then `ssh lab` is enough, and `scp`, `rsync` and `git` use the same entries. `IdentitiesOnly yes` stops ssh from offering every key it knows, which avoids "too many authentication failures". Never turn off `StrictHostKeyChecking`: `accept-new` gives the convenience of trusting new hosts automatically while still blocking a changed key.

[[lab-task:4]]

## The agent

A key with a passphrase asks for it on every use. An **ssh-agent** unlocks keys once and keeps them in memory for the session.

```bash
eval "$(ssh-agent)"      # starts it and sets SSH_AUTH_SOCK and SSH_AGENT_PID
ssh-add ~/.ssh/id_ed25519
ssh-add -l               # list loaded keys
ssh -A bastion           # forward the agent (only to hosts you trust)
```

Desktop sessions usually start an agent for you. In CI, load a deploy key from a secret into a short-lived agent rather than writing it to a shared disk.

[[lab-task:5]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d09-q1", "type": "mcq",
    "prompt": "You rebuild a server and now ssh prints 'REMOTE HOST IDENTIFICATION HAS CHANGED'. What is the correct response?",
    "options": [
      {"id": "a", "text": "Confirm the change is expected (the host was rebuilt), then remove the old entry with ssh-keygen -R host"},
      {"id": "b", "text": "Set StrictHostKeyChecking no in the config for everything"},
      {"id": "c", "text": "Delete your private key and generate a new one"},
      {"id": "d", "text": "Copy your public key into known_hosts"}
    ],
    "correct": "a",
    "explanation": "The warning exists to catch impersonation. Verify the reason, then remove just that host's stale entry. Disabling checking removes the protection for every host." },
  { "id": "d09-q2", "type": "mcq",
    "prompt": "Which file on the server lists the public keys allowed to log in as a user?",
    "options": [
      {"id": "a", "text": "~/.ssh/known_hosts"},
      {"id": "b", "text": "~/.ssh/authorized_keys"},
      {"id": "c", "text": "/etc/ssh/ssh_config"},
      {"id": "d", "text": "~/.ssh/id_ed25519"}
    ],
    "correct": "b",
    "explanation": "authorized_keys holds allowed client public keys. known_hosts is the client's record of server fingerprints, and id_ed25519 is the private key." },
  { "id": "d09-q3", "type": "mcq",
    "prompt": "Why do you run sshd -t -f /etc/ssh/sshd_config before restarting sshd after an edit?",
    "options": [
      {"id": "a", "text": "It restarts the service safely"},
      {"id": "b", "text": "It parses the config and reports errors, so a typo does not lock you out of the server"},
      {"id": "c", "text": "It regenerates the host keys"},
      {"id": "d", "text": "It copies your public key to the server"}
    ],
    "correct": "b",
    "explanation": "A broken config can stop sshd from starting, and then you cannot log in to fix it. The test option checks the syntax and loads the keys without starting a server." }
] }
```
