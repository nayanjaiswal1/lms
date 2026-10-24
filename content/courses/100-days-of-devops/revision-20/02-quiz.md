---
kind: quiz
id_key: 100-days/revision-20/quiz
course: 100-days-of-devops
section: revision-20
section_title: Revision & Test 20
section_position: 120
title: "Test 20: Rollback, capacity and the capstone"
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
    prompt: "Releases v1.9 and v1.10 both exist. Sorting their names as plain text puts v1.10 before v1.9. What goes wrong in a rollback script that does this?"
    options:
      - text: "It picks the wrong target, so use version ordering (sort -V) and a health check before switching"
        correct: true
      - text: "Nothing, text order and version order are the same"
      - text: "The symlink cannot be created"
      - text: "The script runs twice"
    explanation: "Text order is not version order. Combine version order with a health gate so the target is both the right one and a working one."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "The newest nightly backup fails its checksum. What should the restore procedure do?"
    options:
      - text: "Use the newest backup that verifies and accept the larger data loss (RPO), reporting which one it used"
        correct: true
      - text: "Restore it anyway and hope"
      - text: "Stop and wait for the next night"
      - text: "Delete all backups and start empty"
    explanation: "A verified older backup beats an unverified newer one. The price is a longer RPO, which the procedure should report."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A load test shows 200 requests per second at concurrency 4 and still 200 at concurrency 16, while p95 latency quadruples. Where is the knee, and what does the extra concurrency do?"
    options:
      - text: "At about 4: beyond it requests only queue and latency grows without extra throughput"
        correct: true
      - text: "At 16, because the latency is highest there"
      - text: "There is no knee; the service scales linearly"
      - text: "At 1, because that is the lowest latency"
    explanation: "The knee is the smallest load that reaches the maximum throughput. Past it, work waits in a queue."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Peak demand is 600 requests per second and one instance handles 150 at most. You want 30 percent headroom. How many instances?"
    options:
      - text: "6 (600 / (150 x 0.7) = 5.7, rounded up)"
        correct: true
      - text: "4"
      - text: "5"
      - text: "3"
    explanation: "Usable capacity per instance is 105 requests per second; 600 / 105 is 5.7, and instances are whole numbers."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Two builds of the same commit give archives with different checksums. Which are common causes?"
    options:
      - text: "Embedded timestamps, file ownership, and file order in the archive (and the gzip header time)"
        correct: true
      - text: "The commit hash changes every build"
      - text: "Checksums are random by design"
      - text: "The tests were run twice"
    explanation: "Reproducible builds fix every source of variation: times, owners, ordering. Then the checksum identifies exactly one artifact."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A deploy script treats any 200 from /healthz as success. A new version fails to start because its port is taken by the old process. What happens, and what prevents it?"
    options:
      - text: "The old process answers 200 so the deploy looks fine; also compare /version, stop the old process first and watch the new one"
        correct: true
      - text: "The deploy fails correctly"
      - text: "The load balancer fixes it"
      - text: "Nothing can prevent it"
    explanation: "A generic health answer cannot tell which release is serving. Checking the version and the new process catches a failed start."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A postmortem says: 'The incident happened because the on-call engineer was careless.' What is wrong with it, and what is better?"
    options:
      - text: "It blames a person; describe which gap in tests, alerts or process let the failure through, and fix that"
        correct: true
      - text: "Nothing, accountability requires naming people"
      - text: "It is too long"
      - text: "Postmortems should not have action items"
    explanation: "People act reasonably on the information they have. Blame hides systemic causes and makes people hide mistakes; a blameless review finds controls that work."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: your team ships a web service twice a week with a manual copy-and-restart. Last Friday a release doubled the error rate for 40 minutes before a customer reported it, and the last backup of the database turned out to be unrestorable. Design the improvements. Cover the delivery pipeline (checks, artifact, versioning), the deployment (atomic switch, health gate, automatic rollback), monitoring and alerting (what signal, what thresholds, who is told),
      capacity (how you would size the service and test it), backups and disaster recovery (RPO, RTO, restore tests), and how you would run and learn from the next incident (mitigate first, evidence, blameless postmortem with action items). Name the tools, commands, or files you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: a pipeline that runs lint and tests and fails fast, builds one reproducible checksummed artifact and promotes it unchanged; versioned releases kept on disk with an atomic symlink or orchestrator rollout, a health gate that checks the version, and automatic rollback with a non-zero exit; symptom based alerts on error ratio with warning and critical thresholds and an UNKNOWN state, routed to on-call; load tests that find the knee and capacity planning with headroom (demand over 70 percent of measured capacity, N+1); backups with manifests and an automated restore test into a scratch environment, stated RPO and RTO verified in drills, off-site copies; incident practice that mitigates with a rollback before fixing, preserves logs and the bad release, and ends with a blameless postmortem whose action items have an owner and a date and include a test or alert that prevents a repeat. Extra credit for canary releases, error budgets and game days."
---
