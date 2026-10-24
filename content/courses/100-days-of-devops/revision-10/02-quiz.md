---
kind: quiz
id_key: 100-days/revision-10/quiz
course: 100-days-of-devops
section: revision-10
section_title: Revision & Test 10
section_position: 60
title: "Test 10: CI foundations, workflow syntax, matrices, artifacts and secrets"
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
    prompt: "A pipeline has jobs lint, test and build. Build starts even though test failed. What is the most likely cause?"
    options:
      - text: "build does not declare needs: test, so it runs in parallel and independently of the test result"
        correct: true
      - text: "Jobs always run regardless of the others"
      - text: "The test job was skipped by the runner"
      - text: "build uses a different checkout"
    explanation: "Without needs there is no dependency: jobs start in parallel. With needs, a failed dependency makes the dependent job skipped."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You want a workflow to run for pushes to main, but only when files under api/ change. Which trigger is right?"
    options:
      - text: "on: push with branches: [main] and paths: ['api/**']"
        correct: true
      - text: "on: pull_request with a cron schedule"
      - text: "on: workflow_dispatch with an input called api"
      - text: "on: push with tags: ['api']"
    explanation: "branches and paths are filters on the push event; they are combined, so both must match."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A matrix has 3 operating systems and 4 versions, with one exclude and two include entries that add new combinations. How many jobs run?"
    options:
      - text: "13: 12 from the cross product, minus 1 excluded, plus 2 included"
        correct: true
      - text: "7: the lists are added together"
      - text: "12: include and exclude do not change the count"
      - text: "14: exclude is ignored"
    explanation: "Exclude removes a combination from the cross product; include adds combinations that are not there."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your cache key is 'build-${{ github.sha }}'. What is the practical effect?"
    options:
      - text: "Every commit has a new key, so the exact key never hits; only restore-keys prefixes can reuse an older cache"
        correct: true
      - text: "The cache is shared safely across all commits"
      - text: "The cache is never saved"
      - text: "Caches are deleted on every push"
    explanation: "A key that changes on every commit defeats exact hits. Derive the key from the content that determines the cached result, not from the commit."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A deploy job must use the package that the build job produced and tested. What is the correct way?"
    options:
      - text: "The build job uploads it as an artifact and the deploy job downloads that artifact, ideally verifying a checksum"
        correct: true
      - text: "The deploy job rebuilds it from the same commit"
      - text: "The deploy job reads it from the build job's workspace"
      - text: "Print the package to the log and copy it"
    explanation: "Jobs have separate workspaces. Promoting the same artifact guarantees that the tested bytes are the deployed bytes; a rebuild can differ."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A step runs 'echo $API_TOKEN | md5sum' and prints the hash. Is it safe with respect to masking?"
    options:
      - text: "Masking does not cover derived values, so it is not protected by masking, and a hash of a short or guessable secret can be attacked offline"
        correct: true
      - text: "Yes, any output derived from a secret is masked automatically"
      - text: "Yes, hashes are always safe to print"
      - text: "No, because echo is forbidden in workflows"
    explanation: "The runner replaces only the exact secret value. Derived values appear in clear. Avoid printing them, or mask them explicitly."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which value belongs in a repository variable rather than a secret?"
    options:
      - text: "The name of the container registry host"
        correct: true
      - text: "The password for that registry"
      - text: "A deployment SSH private key"
      - text: "A signing key"
    explanation: "A hostname is configuration and is useful to see in logs. Credentials and keys are secrets."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: a team's pipeline is one 25 minute job that installs dependencies, runs all tests on one operating system, builds a package and deploys it, all in one shell script. When a test fails nobody can see the report, deployment uses a password written in the YAML, and a flaky failure on one platform was only found after a customer complained.
      Redesign the pipeline. Explain the stages and the dependencies between them, how you would run the tests on several platforms and see every failure, how dependencies would be cached and what the cache key is, how reports and the package are stored and handed between jobs, how the credentials are stored and kept out of logs, and which triggers you would use. Name the workflow keys involved.
    multiple: false
    options: []
    explanation: "A strong answer covers: separate jobs lint, test, build, deploy with needs so cheap checks go first and failures stop later stages; a matrix over operating systems or versions with fail-fast false so all failures show; a cache keyed by hashFiles of the lock file with restore-keys fallback and a pipeline that works without it; test reports uploaded with if: always(), the package built once, uploaded as an artifact with a checksum and downloaded by the deploy job; credentials as secrets used in the env of the step that needs them, no derived copies in logs, plain settings as variables; triggers: push and pull_request with branch and path filters, workflow_dispatch for manual deploys; deploy only from the main branch. Extra credit for least-privilege tokens and for caching being optional."
---
