---
kind: lesson
stable_key: 100-days/day-65/lesson
course: 100-days-of-devops
section: day-65-roles-vault
section_title: 'Day 65: Roles and Vault'
section_position: 77
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 65: Reusable roles and secrets in the repository'
estimated_minutes: 50
source:
  - original
---

A single playbook grows quickly: ten tasks for one service, then ten more for the next. Roles are Ansible's unit of reuse. Vault is its answer to a different problem: the playbook needs a password, and the playbook lives in version control. Today you build a role and lock a secret into the repository safely.

## Role layout

A role is a directory with fixed subdirectories that Ansible knows how to load.

```
roles/webapp/
  tasks/main.yml        # what the role does (entry point)
  defaults/main.yml     # tunable values, lowest precedence
  vars/main.yml         # values the role insists on, high precedence
  templates/*.j2        # Jinja2 files for the template module
  files/                # static files for the copy module
  handlers/main.yml     # handlers the tasks notify
  meta/main.yml         # author, dependencies on other roles
```

```bash
ansible-galaxy role init --offline roles/webapp   # create the skeleton without a server
```

```yaml
- hosts: app
  roles:
    - webapp
```

Files in `templates/` and `files/` are found by name from inside the role. The `template` module renders Jinja2 with the host's variables: `port={{ webapp_port }}`. `ansible-galaxy install` fetches roles written by others; this lab image has no internet, so you build your own.

[[lab-task:1]]

## Variable precedence for roles

The same variable can be set in many places. Memorise the practical order, lowest to highest: role `defaults` < inventory group vars < host vars < play vars < role `vars` < role parameters (given in the `roles:` list) < extra vars (`-e`). When a value surprises you, `ansible-playbook -v` and a debug task showing `{{ webapp_port }}` plus a search through these places finds it.

Design rules that follow: users of the role tune what is in `defaults/`; put in `vars/` only what the role must not let inventory change; pass per-use settings as role parameters; keep `-e` for one-off overrides. Prefix every role variable with the role name (`webapp_port`) so two roles never collide.

[[lab-task:2]]

## Ansible Vault: encrypted files

Vault encrypts a whole file (or a single value) so it can sit in git next to the playbook.

```bash
ansible-vault encrypt --vault-password-file .vault_pass secrets.yml
ansible-vault view    --vault-password-file .vault_pass secrets.yml
ansible-vault edit    --vault-password-file .vault_pass secrets.yml
ansible-vault rekey   --vault-password-file .vault_pass secrets.yml   # change the password
ansible-vault create  secrets.yml                                      # new encrypted file
```

An encrypted file starts with `$ANSIBLE_VAULT;1.1;AES256` followed by hex text. Treat the password like any key: never commit it, give the file mode 0600, and keep one per environment. A leaked encrypted file is as safe as its password is strong; a leaked password file with the repository is a full leak, and rotating means `rekey` plus changing the real secrets.

[[lab-task:3]]

## Using vault data in a play

Playbooks include encrypted files exactly like plain ones, `vars_files: [secrets.yml]` or `group_vars/` files, and Ansible decrypts them in memory when it is given the password: `--vault-password-file FILE`, `--ask-vault-pass`, or `vault_password_file` in `ansible.cfg`. Add `no_log: true` to every task that handles a secret, otherwise `-v` output and logs print it. Even then the decrypted value reaches the target host, so the destination file needs a restrictive mode.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d65-q1", "type": "mcq",
    "prompt": "You want inventory to be able to change a role's listen port but never its fixed install directory. Where do you put each?",
    "options": [
      {"id": "a", "text": "Port in defaults/main.yml, install directory in vars/main.yml"},
      {"id": "b", "text": "Both in defaults/main.yml"},
      {"id": "c", "text": "Port in vars/main.yml, install directory in defaults/main.yml"},
      {"id": "d", "text": "Both in tasks/main.yml"}
    ],
    "correct": "a",
    "explanation": "Defaults have the lowest precedence and invite overrides, while role vars beat inventory variables and so stay fixed unless someone passes a role parameter or -e." },
  { "id": "d65-q2", "type": "mcq",
    "prompt": "Which statement about committing an ansible-vault encrypted file to git is correct?",
    "options": [
      {"id": "a", "text": "It is safe as long as the vault password is kept out of the repository and is strong"},
      {"id": "b", "text": "It is never safe, encryption can be removed with ansible-vault decrypt without a password"},
      {"id": "c", "text": "It is safe even if the vault password file is committed beside it"},
      {"id": "d", "text": "It is only safe in a private repository"}
    ],
    "correct": "a",
    "explanation": "The security rests entirely on the password. Keep it in a secret store or outside the repository, restrict its file mode, and rekey if it ever leaks." }
] }
```
