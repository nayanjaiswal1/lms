---
kind: quiz
id_key: 100-days/revision-12/quiz
course: 100-days-of-devops
section: revision-12
section_title: Revision & Test 12
section_position: 72
title: "Test 12: Terraform basics, variables, state, modules, workspaces"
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
    prompt: "A CI job must apply exactly the changes a reviewer approved on a pull request. Which approach does that?"
    options:
      - text: "Save the plan with plan -out during review and run apply on that plan file"
        correct: true
      - text: "Run apply -auto-approve on the main branch after merge"
      - text: "Run refresh before apply"
      - text: "Run destroy and then apply"
    explanation: "A saved plan freezes the exact actions. A fresh apply re-plans and may include changes that appeared since the review."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A variable port has default 8080. terraform.tfvars sets port = 9090, TF_VAR_port=7070 is exported, and you run terraform apply -var-file=prod.tfvars where prod.tfvars sets port = 6060. Which value is used?"
    options:
      - text: "6060"
        correct: true
      - text: "7070"
      - text: "9090"
      - text: "8080"
    explanation: "-var-file and -var are the highest precedence, above terraform.tfvars, then the environment, then the default."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your plan shows 1 to destroy and 1 to add for a database after a teammate only renamed its resource block. What is the cleanest way to avoid recreating it?"
    options:
      - text: "Add a moved block (or run terraform state mv) from the old address to the new one"
        correct: true
      - text: "Apply and restore from backup"
      - text: "Use terraform state rm and apply"
      - text: "Mark the output as sensitive"
    explanation: "Terraform tracks resources by address. A moved block records the rename in code so the existing object is adopted at the new address."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why must terraform.tfstate not be committed to a public repository even if your outputs are marked sensitive?"
    options:
      - text: "State stores all attribute values, including secrets, in plain text"
        correct: true
      - text: "State files are too large for git"
      - text: "Git cannot diff JSON"
      - text: "Terraform refuses to read state from a repository"
    explanation: "sensitive only redacts console output. Every resource attribute, including generated passwords, is in the state."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You manage five servers with count over a list and remove the first name from the list. What does the next plan do?"
    options:
      - text: "Replaces or shifts the later servers because instance indexes change"
        correct: true
      - text: "Removes only the first server"
      - text: "Nothing, count tracks names"
      - text: "Fails with a lock error"
    explanation: "count addresses instances by position. for_each with stable keys avoids the shift."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your company wants production changes to need separate credentials and a separate approval from dev. Are workspaces in one directory a good fit?"
    options:
      - text: "No: workspaces share code, backend and credentials, so use separate directories or accounts for prod"
        correct: true
      - text: "Yes: each workspace has its own provider credentials"
      - text: "Yes: workspaces are encrypted separately"
      - text: "Yes, but only with count"
    explanation: "A workspace only separates state. Isolation of credentials and of how a code change reaches prod needs separate configurations or accounts."
  - id_key: q7
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: your team keeps Terraform state on one engineer's laptop in terraform.tfstate. Two engineers have both applied the same configuration from their own copies and now
      the real environment and each state disagree. The configuration also creates a database password with a random resource and exposes it as an output. Explain what went wrong,
      how you would move to a shared backend safely, what that backend must provide, and how you would treat the password and the state contents. Name the commands you would use and
      how you would check that the migration changed nothing.
    multiple: false
    options: []
    explanation: "A strong answer says local state is a single copy with no locking, so concurrent applies diverge. Pick one authoritative state (or reconcile with plan and import/state commands), add a backend block with a remote store that gives shared access, locking, versioning and encryption, run terraform init -migrate-state, and check with terraform plan -detailed-exitcode returning 0 and state list matching. Remove the local copies. The password is stored in plain text in the state even when the output is sensitive, so restrict backend access, encrypt at rest, never commit state, and rotate the password if the state was exposed. Mentions of workspaces or separate states per environment, and CI as the only applier, earn extra credit."
---
