---
kind: quiz
id_key: 100-days/revision-18/quiz
course: 100-days-of-devops
section: revision-18
section_title: Revision & Test 18
section_position: 108
title: "Test 18: Scanning, secrets, policy and pod security"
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
    prompt: "A dependency scan finds a HIGH vulnerability whose fix is only in a new major version. Tests break after upgrading. What is the best path?"
    options:
      - text: "Fix the breakage if feasible; otherwise assess exposure, mitigate or replace the package, and record any accepted risk with an owner and an expiry date"
        correct: true
      - text: "Add the CVE to a permanent ignore file"
      - text: "Lower the severity in the report"
      - text: "Stop running the scanner on that repository"
    explanation: "A major upgrade is real work, but hiding the finding is not a decision. An expiring, reasoned exception keeps the risk visible."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why does a gitleaks scan with --no-git give too few findings after a team 'removed' a key from the code?"
    options:
      - text: "The key is gone from the files but still present in earlier commits, which only a history scan reads"
        correct: true
      - text: "gitleaks cannot read Python files"
      - text: "--no-git scans only binary files"
      - text: "The key was encrypted by git"
    explanation: "Removal changes the tip, not the past. Everyone with a clone still has the old commits."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "After filter-branch rewrote the history, a scan of the repository still finds the old secret. Which leftovers should you check?"
    options:
      - text: "The refs/original backup, the reflog and unreachable objects that have not been pruned"
        correct: true
      - text: "The README file"
      - text: "The scanner's cache of lower-case letters"
      - text: "Nothing, rewriting is always complete"
    explanation: "Git keeps the old history for recovery. Delete the backup ref, expire the reflog and garbage-collect with pruning."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A semgrep rule flags every call to subprocess.run, including the ones using a list of arguments. What is the main cost?"
    options:
      - text: "False positives teach developers to ignore the tool, so real findings are lost; narrow the pattern to shell=True"
        correct: true
      - text: "The scan becomes slower than the code"
      - text: "The code stops compiling"
      - text: "The rule can no longer match anything"
    explanation: "A rule people trust and act on is worth more than a broad one they learn to skip."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A Rego deny rule reads input.spec.template.spec.containers. A bare Pod is applied. What happens to the rule?"
    options:
      - text: "The path is undefined for a Pod, so the rule is false and the Pod passes unchecked; add a rule for the Pod shape and test it"
        correct: true
      - text: "conftest rejects the Pod automatically"
      - text: "Rego converts the Pod to a Deployment"
      - text: "conftest crashes"
    explanation: "Undefined makes a rule silently false. Policy tests must include every document shape you mean to cover."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A namespace enforces the baseline Pod Security level. A team wants to move to restricted without breaking running workloads. What is the safe way?"
    options:
      - text: "Add warn and audit labels at restricted first, fix what they report, then switch enforce to restricted"
        correct: true
      - text: "Switch enforce to restricted immediately and see what fails"
      - text: "Delete the namespace labels"
      - text: "Use enforce-version: latest and hope"
    explanation: "warn and audit show violations without blocking anything, so you can fix manifests before enforcement."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You add a default-deny egress NetworkPolicy to a namespace and the application can no longer reach other services by name. Why?"
    options:
      - text: "DNS lookups to the cluster DNS are egress traffic too, so they must be allowed explicitly"
        correct: true
      - text: "NetworkPolicies delete the DNS records"
      - text: "Egress rules only affect IPv6"
      - text: "Names are cached by the policy"
    explanation: "Default deny covers every connection, including the UDP and TCP port 53 queries that resolve names."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you join a team that deploys a Python API in a container to Kubernetes. The repository holds a committed .env file with a cloud key, the Dockerfile uses FROM python:latest and runs as root, the dependencies are unpinned, nothing scans anything, and the Deployment runs privileged with the Docker socket mounted. Design the first month of work to make this safe. Cover what you would do about
      the leaked key (order of actions), how secrets reach the application afterwards, which scans run in CI and what makes a build fail, how exceptions are recorded, which policies you would enforce on the manifests and in the cluster (and how you would test them), how the pod is hardened and isolated on the network, and how you would roll the changes out without breaking production. Name the tools, commands or settings you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: rotate and revoke the key first, check access logs, then purge history (filter-branch or filter-repo, delete backup refs, expire reflog) and have everyone re-clone; secrets from the environment or a secrets manager with .env.example and .gitignore, a pre-commit and CI gitleaks scan; pinned dependencies and base image by tag and digest, non-root user, health check; trivy fs (SCA) and trivy config in CI with --exit-code on HIGH/CRITICAL fixable findings, semgrep for SAST with tested rules, an ignore file with statement and expiry for accepted risks; conftest/OPA policies for images (no latest, approved registries from data), resource limits and security context, with opa test including mutation-style cases, also enforced in the cluster through admission (Gatekeeper/Kyverno or Pod Security Admission); securityContext restricted settings, read-only root with emptyDir, no hostPath or docker.sock; namespace PSA labels rolled out with warn and audit first; default-deny NetworkPolicy with DNS and specific allows; staged rollout, canary and rollback. Extra credit for SBOMs and image signing."
---
