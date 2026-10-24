---
kind: quiz
id_key: 100-days/revision-19/quiz
course: 100-days-of-devops
section: revision-19
section_title: Revision & Test 19
section_position: 114
title: "Test 19: Supply chain, hardening, triage, chaos and backups"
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
    prompt: "A deployment manifest references image app:1.4. Why is that weaker than app@sha256:..., and what does signing add?"
    options:
      - text: "A tag can be moved to different content; a digest names exact content, and a signature adds proof of who published it"
        correct: true
      - text: "Tags are encrypted, digests are not"
      - text: "Digests are only for private registries"
      - text: "Signing makes the image smaller"
    explanation: "Pinning by digest fixes the content, signing fixes the origin. Together they stop both a swapped image and a forged one."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A pipeline runs `cosign verify` with no key or identity arguments policy and treats exit code 0 as safe. What is the flaw?"
    options:
      - text: "Verification must be against an expected key or identity; accepting any valid signature accepts an attacker's own signature"
        correct: true
      - text: "cosign cannot verify images"
      - text: "Exit code 0 means the image is unsigned"
      - text: "Nothing, signatures are always trusted"
    explanation: "A signature only says someone signed. Trust comes from pinning whose signature you accept."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "After hardening sshd you reload it and a Match block for the deploy user still allows passwords. How do you find the effective setting for that user?"
    options:
      - text: "Run sshd -T with a connection spec (-C user=...,host=...,addr=...) so Match blocks are evaluated"
        correct: true
      - text: "Read only the top of sshd_config"
      - text: "Restart the machine"
      - text: "Check the user's shell history"
    explanation: "Match blocks override the global settings for matching connections. sshd -T with -C prints what would really apply."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Errors spike at 14:02. The logs show a database timeout at 14:01, and a deploy finished at 13:58. What is the best next step?"
    options:
      - text: "Mitigate by rolling back the deploy if users are affected, then confirm the cause by comparing before/after metrics and the deploy diff"
        correct: true
      - text: "Restart every service at random"
      - text: "Wait for more data for a day"
      - text: "Blame the database team"
    explanation: "Correlation of a recent change with the first anomaly is a hypothesis. Roll back to stop the harm, then prove or disprove it with evidence."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A chaos experiment kills one of three replicas. What must be defined before it starts?"
    options:
      - text: "The steady state to measure, the hypothesis, the blast radius and when to abort"
        correct: true
      - text: "Nothing, chaos is random"
      - text: "Only the time of day"
      - text: "A promise that nothing will break"
    explanation: "An experiment without a measurable steady state and an abort condition is just an outage."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "The backup job reports success every night. Why is that not enough?"
    options:
      - text: "Success of the dump does not prove it restores; restore into a fresh database regularly and compare row counts or checksums"
        correct: true
      - text: "Backups are never needed with replicas"
      - text: "A larger file is always correct"
      - text: "Restores are only needed once a year"
    explanation: "Replicas copy mistakes too and a dump can be incomplete or unreadable. Only a tested restore proves recoverability."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A table was dropped by mistake at 10:15 and the last nightly dump is from 02:00. What would have allowed recovery to 10:14?"
    options:
      - text: "Continuous WAL archiving with point-in-time recovery on top of a base backup"
        correct: true
      - text: "A second nightly dump"
      - text: "A bigger disk"
      - text: "A faster restore"
    explanation: "A nightly dump restores to 02:00 at best. Point-in-time recovery replays the log up to just before the mistake."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: a release goes out on Friday. Within minutes checkout errors rise, the on-call finds the database refusing connections, and the team learns the nightly backup job has been failing silently for three weeks. Write the incident plan and the follow-up. Cover first response and mitigation, how you establish the cause from evidence (what you compare and in which order), how you would restore service and data safely,
      how images and the release process should be changed so only known artifacts can run (digests, signing, verification), what host and access hardening you would check, how you would test recovery regularly, and which chaos experiment would have exposed the weakness earlier.
    multiple: false
    options: []
    explanation: "A strong answer covers: declare the incident, assign roles, mitigate first (roll back the release, shed load, raise the connection limit only as a stop-gap); evidence order: symptom and start time, what changed (deploy diff, config), first anomaly in logs, confirmation in metrics or a second log; restore data with a tested procedure into a fresh database, verify counts and checksums, use point-in-time recovery where available; the backup failure as its own finding with an alert on missing or failed backups and a scheduled restore test; supply chain: pin images by digest, sign in CI and verify against a pinned key or identity at deploy, keep an SBOM; hardening review of access (keys only, least privilege, audited permissions); a blameless postmortem with timeline, root cause, contributing factors and owned actions; chaos experiments such as killing the database connection or restoring from the latest backup in a game day, with a steady state and abort condition."
---
