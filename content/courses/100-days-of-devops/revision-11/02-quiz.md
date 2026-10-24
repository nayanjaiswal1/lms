---
kind: quiz
id_key: 100-days/revision-11/quiz
course: 100-days-of-devops
section: revision-11
section_title: Revision & Test 11
section_position: 66
title: "Test 11: Publishing, pipeline security, deployment strategies, releases and debugging"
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
    prompt: "A team rebuilds a release from source a month later to verify it and gets a different checksum. The code is identical. Which practice fixes this?"
    options:
      - text: "Make the build reproducible: fixed file order, timestamps and owners, and no embedded build time"
        correct: true
      - text: "Use a longer checksum"
      - text: "Never verify releases"
      - text: "Compress twice"
    explanation: "Differences come from metadata in the build output. Removing nondeterminism makes the output a function of the source."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A publish job runs for pull requests from forks too and has access to a registry token. What is the risk, and what is the fix?"
    options:
      - text: "Untrusted code could use the token; run publish only for pushes to the protected branch and keep write permissions out of pull request runs"
        correct: true
      - text: "No risk, pull requests are always reviewed first"
      - text: "The only risk is a slower build"
      - text: "The fix is to print the token in the log so reviewers can see it"
    explanation: "Workflows from forks run code nobody reviewed. Privileged jobs must be tied to trusted events and refs."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why do teams pin actions to a commit SHA and let a bot propose updates?"
    options:
      - text: "A SHA cannot be moved, so the reviewed code is what runs; the bot keeps pins current in reviewable pull requests"
        correct: true
      - text: "SHAs make the download faster"
      - text: "Tags are not valid in YAML"
      - text: "Bots can merge without review, which is the goal"
    explanation: "Pinning gives integrity, updates stay deliberate. Without pins a compromised tag changes what your pipeline executes."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A workflow step does: echo \"branch: ${{ github.head_ref }}\". A branch is named x\"; id; \". What is the correct reading?"
    options:
      - text: "Script injection: the branch name is substituted into the script text and the command id would run; pass it via env: and quote it"
        correct: true
      - text: "Branch names are always safe"
      - text: "The platform removes quotes from branch names"
      - text: "Only issue titles can be dangerous"
    explanation: "Any value an outsider controls (branch names, titles, messages) must be treated as data, never as script text."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A blue-green switch is done with 'rm live && ln -s servers/green live'. What is wrong with it?"
    options:
      - text: "Between the two commands there is no live link, so requests fail; create a temporary link and rename it over live atomically"
        correct: true
      - text: "Symlinks cannot point at directories"
      - text: "Nothing, the commands run instantly"
      - text: "It deploys to the wrong server"
    explanation: "Atomic replacement (rename) never exposes a state without a target. Remove-then-create does."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Since tag v2.3.1 the history has: 'docs: fix a link', 'chore: update tooling', 'fix(api): handle empty body'. What does automated versioning produce?"
    options:
      - text: "2.3.2: the only releasable change is a fix"
        correct: true
      - text: "2.4.0"
      - text: "3.0.0"
      - text: "No release, since docs and chores came first"
    explanation: "Docs and chore commits are ignored; the fix makes a patch release. Order of commits inside the range does not matter."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A job finishes green but its log shows 'deploying release-' with nothing after it. Which is the most probable cause?"
    options:
      - text: "A value from an earlier job was never passed on as an output, so the expression evaluated to an empty string"
        correct: true
      - text: "Deployments always print a dash"
      - text: "The runner trimmed the text"
      - text: "The job was cancelled"
    explanation: "Undefined or missing outputs expand to an empty string without failing. Guard required values and check them before use."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: a small company deploys by hand: a developer builds on a laptop, copies a tarball to three servers one by one and restarts the service. Last month an update broke one server for hours, and two releases could not be reproduced because nobody knew which build was running.
      Design the release pipeline. Cover how versions and release notes are produced, how the package is built and verified, how it is published and made immutable, how the rollout reaches the servers (choose a strategy and justify it, including health checks and rollback), what protects the pipeline itself (permissions, pinned actions, secrets, untrusted input) and how you would check workflows before they reach the server. Name the commands, keys or tools you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: conventional commits to derive the semantic version and the changelog, release triggered by pushing a tag with full history; reproducible build in CI, checksum and the artifact promoted from build to deploy; publish only from the protected branch with contents: write on that job, immutable versions (skip if exists); a rolling or blue-green or canary rollout with health checks before continuing, automatic restore or switch back, and the version of each server recorded; pipeline hardening: pinned action SHAs, least-privilege token proven by a probe, secrets in env of single steps and no derived values in logs, untrusted text passed through env; actionlint and shellcheck in the pipeline and locally; protected release tags. Extra credit for observability of the rollout and for rehearsing rollbacks."
---
