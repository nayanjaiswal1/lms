---
kind: quiz
id_key: 100-days/revision-13/quiz
course: 100-days-of-devops
section: revision-13
section_title: Revision & Test 13
section_position: 78
title: "Test 13: Backends, drift, Ansible, roles and Vault"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your pipeline applies to an S3 backend. After the runner was killed, every later run fails with an existing lock held by a job that no longer exists. What do you do?"
    options:
      - text: "Confirm from the lock info that the holder is gone, then run terraform force-unlock with that lock ID"
        correct: true
      - text: "Add -lock=false to the apply in the pipeline permanently"
      - text: "Delete the remote state object"
      - text: "Run terraform init -reconfigure"
    explanation: "A stale lock is cleared explicitly once you know nobody is writing. Disabling locking or deleting state removes the protection or the data."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A nightly job runs terraform plan -detailed-exitcode against production and exits 2. What does this tell you?"
    options:
      - text: "The plan contains changes: either the code changed or the real infrastructure drifted from the state"
        correct: true
      - text: "The plan failed with an error"
      - text: "The state is locked"
      - text: "Terraform needs to be upgraded"
    explanation: "0 means no changes, 1 an error, 2 changes. A scheduled run with no code change that returns 2 points at drift."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A resource was created by hand in a console. You add its resource block and run terraform import. The next plan wants to change two arguments. What is the correct reading?"
    options:
      - text: "The code differs from the real object; edit the arguments until the plan is empty, or consciously let Terraform change the object"
        correct: true
      - text: "The import did not work and must be repeated"
      - text: "Import always recreates the object"
      - text: "Terraform cannot manage imported objects"
    explanation: "Import fills the state only. The remaining plan shows the gap between code and reality, and you choose which side moves."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which host pattern selects every host in group web except web2?"
    options:
      - text: "'web:!web2'"
        correct: true
      - text: "'web-web2'"
      - text: "'web&web2'"
      - text: "'!web2'"
    explanation: "A colon unions, ':!' excludes and ':&' intersects. Quote the pattern so the shell does not interpret ! or &."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your playbook restarts a service with a normal task, and every run, even with no changes, shows changed and bounces the service. What is the idiomatic fix?"
    options:
      - text: "Make the restart a handler notified by the tasks that change the configuration"
        correct: true
      - text: "Add ignore_errors: true to the restart task"
      - text: "Run the playbook less often"
      - text: "Use shell instead of the service module"
    explanation: "A handler runs only when a notifying task changed something, and once per play, so unchanged runs leave the service alone."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A role variable webapp_port is in defaults/main.yml and also in group_vars/app.yml. The playbook passes nothing else. Which value is used?"
    options:
      - text: "The group_vars value, because role defaults have the lowest precedence"
        correct: true
      - text: "The defaults value, because the role defined it first"
      - text: "Ansible reports a duplicate variable error"
      - text: "Whichever file sorts first alphabetically"
    explanation: "Defaults are the lowest precedence on purpose, so any inventory variable overrides them. Variables in vars/main.yml would instead beat the inventory."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which practice keeps an ansible-vault encrypted secrets.yml safe in a shared git repository?"
    options:
      - text: "Keep the vault password file out of the repository with restrictive permissions, and use no_log on tasks that handle the secret"
        correct: true
      - text: "Commit the vault password file next to it so CI can find it"
      - text: "Rename the file to something unobvious"
      - text: "Base64-encode the password inside the playbook"
    explanation: "Vault security is the password's security. Store it in a secret store, restrict its mode and keep secrets out of logs with no_log."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you inherit a small service whose server was set up by hand. You must put it under code. The proposal is Terraform for the config files it manages and an Ansible playbook for packages, files and the
      service restart. The database password is currently in a plain-text file in the repository, and an on-call engineer once edited the live config directly during an incident. Describe how you would bring the existing
      objects under Terraform without recreating them, how you would detect and handle future manual edits, how the Ansible run should be structured so that running it twice is safe and the service restarts only when needed,
      and how you would handle the password. Name the commands or features you would use and how you would prove each step worked.
    multiple: false
    options: []
    explanation: "A strong answer covers: write resource blocks and terraform import (or import blocks), iterate until plan -detailed-exitcode returns 0; remote backend with locking and a scheduled plan that alerts on exit 2 to catch drift, then decide per case to revert by apply or accept by changing code first; an inventory with groups and group_vars, a role with defaults for tunables, idempotent modules, handlers notified by config changes, --check --diff as preview and a second run with changed=0 as proof; the password encrypted with ansible-vault (or an external secret store), password file kept out of git with mode 0600, no_log on tasks, and rotation because the old plain-text password is in git history. Mentions of restricting who can edit live config or of an incident process that records the manual change as a follow-up code change earn extra credit."
---
