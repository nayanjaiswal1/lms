---
kind: lesson
stable_key: 100-days/day-09/lesson
course: 100-days-of-devops
section: day-09-ssh
section_title: 'Day 9: SSH keys, config and agent'
section_position: 10
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 9: Log in with keys, not passwords'
estimated_minutes: 55
source:
  - original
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
