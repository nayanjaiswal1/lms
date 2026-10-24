---
kind: lesson
id_key: 100-days/day-65/lesson
course: 100-days-of-devops
section: day-65-roles-vault
section_title: "Day 65: Roles and Vault"
section_position: 77
title: "Day 65: Reusable roles and secrets in the repository"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-iac:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-65
    mkdir -p "$D/.orig"
    printf '[app]\napp1 ansible_connection=local\n' > "$D/inventory.ini"
    if [ ! -e "$D/.seeded" ]; then
      pw=$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n')
      printf 'db_user: appuser\ndb_password: %s\n' "$pw" > "$D/.orig/secrets.yml"
      cp "$D/.orig/secrets.yml" "$D/secrets.yml"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: role-layout
    title: Create a role with ansible-galaxy
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-65/` create the role `webapp` under `roles/` with `ansible-galaxy role init --offline roles/webapp`. Fill it in: `defaults/main.yml` defines `webapp_port: 8080`, `webapp_env: dev` and `webapp_conf: /home/labuser/work/day-65/out/app.conf`; `templates/app.conf.j2` renders the two lines `port=<webapp_port>` and `env=<webapp_env>`; `tasks/main.yml` has a `template` task that writes the template to `{{ webapp_conf }}`. Add `site.yml` (hosts `app`, no fact gathering) that applies the role. Running it twice must end with `changed=0`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-65
      cd "$D" || exit 1
      for f in tasks/main.yml defaults/main.yml templates/app.conf.j2 meta/main.yml handlers/main.yml; do [ -s "roles/webapp/$f" ] || exit 1; done
      grep -q 'galaxy_info' roles/webapp/meta/main.yml || exit 1
      rm -rf out
      recap() { sed -n 's/^app1 .*: ok=[0-9]* *changed=\([0-9]*\) *unreachable=0 *failed=0.*/\1/p'; }
      c1=$(ansible-playbook -i inventory.ini site.yml 2>&1 | recap)
      c2=$(ansible-playbook -i inventory.ini site.yml 2>&1 | recap)
      [ -n "$c1" ] && [ "$c1" -gt 0 ] && [ "$c2" = "0" ] || exit 1
      [ "$(cat out/app.conf)" = "$(printf 'port=8080\nenv=dev')" ]
    hint_context: |
      Hint 1: `ansible-galaxy role init --offline roles/webapp` creates the standard directory skeleton (tasks, defaults, vars, templates, handlers, meta, files, tests). `--offline` stops it from contacting a server.
      Hint 2: the `template` module renders a Jinja2 file from the role's `templates/` directory: `src: app.conf.j2`. Role files are found by name automatically, so `src` needs no path. `template` does not create a missing parent directory, so add a `file` task with `state: directory` and `path: "{{ webapp_conf | dirname }}"` first.
      Hint 3: `site.yml` is `- hosts: app`, `gather_facts: false`, `roles: [webapp]`. Run `ansible-playbook -i inventory.ini site.yml` twice.
    explanation_context: 'A role packages tasks, default values, templates and handlers behind one name, with a fixed layout so that anyone can find things and so playbooks stay short. `defaults/main.yml` holds values meant to be overridden. The check reads the role''s files, runs your playbook against a clean output directory, requires the second run to change nothing and compares the rendered file. `ansible-galaxy` also installs shared roles from a server, which is not needed here.'
    solution_script: |
      cd /home/labuser/work/day-65
      rm -rf roles/webapp
      ansible-galaxy role init --offline roles/webapp >/dev/null 2>&1
      cat > roles/webapp/defaults/main.yml <<'EOF'
      webapp_port: 8080
      webapp_env: dev
      webapp_conf: /home/labuser/work/day-65/out/app.conf
      EOF
      cat > roles/webapp/templates/app.conf.j2 <<'EOF'
      port={{ webapp_port }}
      env={{ webapp_env }}
      EOF
      cat > roles/webapp/tasks/main.yml <<'EOF'
      - name: Config directory exists
        ansible.builtin.file:
          path: "{{ webapp_conf | dirname }}"
          state: directory
      - name: Config is rendered
        ansible.builtin.template:
          src: app.conf.j2
          dest: "{{ webapp_conf }}"
      EOF
      cat > site.yml <<'EOF'
      - hosts: app
        gather_facts: false
        roles:
          - webapp
      EOF
  - id_key: precedence
    title: Place variables where they belong
    points: 25
    is_stateful: true
    description: |
      Now configure the role for production without editing its defaults. In `site.yml` pass the role parameter `webapp_port: 9090`. In `roles/webapp/vars/main.yml` set `webapp_env: prod`, a value of the role that callers must not override from inventory. Keep `webapp_port` and `webapp_conf` in `defaults/main.yml` so inventory can still change them. Running `site.yml` must write `port=9090` and `env=prod`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-65
      cd "$D" || exit 1
      rm -rf out
      ansible-playbook -i inventory.ini site.yml >/dev/null 2>&1 || exit 1
      [ "$(cat out/app.conf)" = "$(printf 'port=9090\nenv=prod')" ] || exit 1
      # A bare role call with inventory variables: defaults lose, role vars win.
      T=$(mktemp -d)
      mkdir -p "$T/group_vars"
      printf '[app]\napp1 ansible_connection=local\n' > "$T/inventory.ini"
      printf 'webapp_port: 5555\nwebapp_env: from-group\n' > "$T/group_vars/app.yml"
      printf -- '- hosts: app\n  gather_facts: false\n  roles:\n    - webapp\n' > "$T/p.yml"
      ANSIBLE_ROLES_PATH="$D/roles" ansible-playbook -i "$T/inventory.ini" "$T/p.yml" -e "webapp_conf=$T/app.conf" >/dev/null 2>&1 || { rm -rf "$T"; exit 1; }
      res=$(cat "$T/app.conf"); rm -rf "$T"
      [ "$res" = "$(printf 'port=5555\nenv=prod')" ]
    hint_context: |
      Hint 1: precedence from low to high includes: role defaults, inventory group variables, host variables, play variables, role vars (`vars/main.yml`), role parameters, extra variables (`-e`). Defaults are easy to override, `vars/main.yml` is hard to override from inventory.
      Hint 2: a role parameter is given where the role is used: `roles:` entry as a mapping with `role: webapp` and `webapp_port: 9090`. `vars/main.yml` was created by `ansible-galaxy init` and is only a comment.
      Hint 3: `site.yml`: `roles:` then `- role: webapp` with `webapp_port: 9090` indented under it; `roles/webapp/vars/main.yml`: `webapp_env: prod`. Remove `webapp_env` from nowhere: the default `dev` stays in defaults and is simply beaten.
    explanation_context: 'The rule of thumb: put things users should tune into `defaults/` (lowest precedence, so inventory, play and command line all win) and facts the role insists on into `vars/` (inventory cannot override them). The verifier runs the role against an inventory that sets both variables and expects the port to follow the inventory (default) while the environment stays `prod` (role var). `-e` on the command line still beats everything, which is why it is for emergencies.'
    solution_script: |
      cd /home/labuser/work/day-65
      cat > roles/webapp/vars/main.yml <<'EOF'
      webapp_env: prod
      EOF
      cat > site.yml <<'EOF'
      - hosts: app
        gather_facts: false
        roles:
          - role: webapp
            webapp_port: 9090
      EOF
  - id_key: vault-encrypt
    title: Encrypt a secrets file with Vault
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-65/secrets.yml` holds a database user and a password in plain text, which must not be committed. Choose a vault password, store it in `/home/labuser/work/day-65/.vault_pass` (one line, readable only by you, mode `0600`), and encrypt `secrets.yml` in place with `ansible-vault` using that file. Afterwards the file must be encrypted, must not contain the password in clear text, and must decrypt with your password file to exactly the original content.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-65
      cd "$D" || exit 1
      [ -s .vault_pass ] || exit 1
      m=$(stat -c %a .vault_pass); [ "$m" = "600" ] || [ "$m" = "400" ] || exit 1
      [ "$(head -n1 secrets.yml)" = '$ANSIBLE_VAULT;1.1;AES256' ] || exit 1
      pw=$(sed -n 's/^db_password: //p' .orig/secrets.yml)
      [ -n "$pw" ] && ! grep -qF -- "$pw" secrets.yml || exit 1
      ansible-vault view --vault-password-file .vault_pass secrets.yml 2>/dev/null > /tmp/day65-view.$$ || { rm -f /tmp/day65-view.$$; exit 1; }
      cmp -s /tmp/day65-view.$$ .orig/secrets.yml; r=$?
      rm -f /tmp/day65-view.$$
      [ $r -eq 0 ]
    hint_context: |
      Hint 1: `ansible-vault` has subcommands `create`, `encrypt`, `decrypt`, `view`, `edit`, `rekey`. A password can be typed or read from a file with `--vault-password-file`.
      Hint 2: create the password file without echoing it into your shell history if you like (`read -s`), then `chmod 600 .vault_pass`. Encrypt with `ansible-vault encrypt --vault-password-file .vault_pass secrets.yml`.
      Hint 3: `umask 077; echo 'my-long-passphrase' > .vault_pass; ansible-vault encrypt --vault-password-file .vault_pass secrets.yml; ansible-vault view --vault-password-file .vault_pass secrets.yml`.
    explanation_context: 'Vault encrypts the file with AES-256 and puts a header line (`$ANSIBLE_VAULT;1.1;AES256`) on top, so it can be committed. The key (the password file) must never be committed: keep it outside the repository or in a CI secret, with restrictive permissions. The check is strict on purpose: encrypted header, password absent from the file, and a round trip with your own password file that returns the original content, so a fake header or the wrong password fails.'
    solution_script: |
      cd /home/labuser/work/day-65
      cp .orig/secrets.yml secrets.yml
      ( umask 077; echo 'correct-horse-battery-staple' > .vault_pass )
      chmod 600 .vault_pass
      ansible-vault encrypt --vault-password-file .vault_pass secrets.yml >/dev/null 2>&1
  - id_key: vault-playbook
    title: Use the encrypted file in a playbook
    points: 25
    is_stateful: true
    description: |
      Write `secure.yml` (hosts `app`, no fact gathering) that loads `secrets.yml` with `vars_files` and writes `/home/labuser/work/day-65/out/db.env` with the single line `DB_PASSWORD=<db_password>`, mode `0600`, using the `copy` module with `no_log: true` so the secret never appears in output. Run with `ansible-playbook -i inventory.ini secure.yml --vault-password-file .vault_pass`. Without the password file the playbook must fail, and `secrets.yml` must stay encrypted.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-65
      cd "$D" || exit 1
      [ "$(head -n1 secrets.yml)" = '$ANSIBLE_VAULT;1.1;AES256' ] || exit 1
      grep -q 'no_log' secure.yml || exit 1
      rm -f out/db.env
      if ansible-playbook -i inventory.ini secure.yml >/dev/null 2>&1; then exit 1; fi
      [ ! -e out/db.env ] || exit 1
      pw=$(sed -n 's/^db_password: //p' .orig/secrets.yml)
      ansible-playbook -i inventory.ini secure.yml --vault-password-file .vault_pass 2>&1 | grep -qF -- "$pw" && exit 1
      [ "$(cat out/db.env 2>/dev/null)" = "DB_PASSWORD=$pw" ] || exit 1
      [ "$(stat -c %a out/db.env)" = "600" ] || exit 1
      c=$(ansible-playbook -i inventory.ini secure.yml --vault-password-file .vault_pass 2>&1 | sed -n 's/^app1 .*changed=\([0-9]*\) .*/\1/p')
      [ "$c" = "0" ]
    hint_context: |
      Hint 1: `vars_files: [secrets.yml]` loads variables from a file at play level and decrypts vault files transparently when a vault password is available.
      Hint 2: `ansible.builtin.copy` with `content: "DB_PASSWORD={{ db_password }}\n"`, `dest`, `mode: "0600"` and `no_log: true` on the task. `no_log` hides the task's arguments and result in output and logs.
      Hint 3: the playbook is one play with `vars_files: - secrets.yml` and one task. Also create the directory first if `out/` is missing (`file` with `state: directory`).
    explanation_context: 'The playbook only needs the password at run time, so CI can supply the file from its secret store. The check runs the playbook twice: without the password file it must fail and write nothing, with it the target file must contain the real password in mode 0600, the secret must not be printed, and a second run must change nothing. In team setups `vault_password_file` in `ansible.cfg` or vault IDs (`--vault-id prod@file`) separate environments.'
    solution_script: |
      cd /home/labuser/work/day-65
      cat > secure.yml <<'EOF'
      - hosts: app
        gather_facts: false
        vars_files:
          - secrets.yml
        tasks:
          - name: Output directory exists
            ansible.builtin.file:
              path: /home/labuser/work/day-65/out
              state: directory
          - name: Database credentials file
            ansible.builtin.copy:
              content: "DB_PASSWORD={{ db_password }}\n"
              dest: /home/labuser/work/day-65/out/db.env
              mode: "0600"
            no_log: true
      EOF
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
