---
kind: quiz
id_key: 100-days/revision-17/quiz
course: 100-days-of-devops
section: revision-17
section_title: Revision & Test 17
section_position: 102
title: "Test 17: DNS, messaging, serverless, cost and Terraform"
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
    prompt: "You need example.com (the bare domain) to point at a load balancer. Why is a CNAME the wrong record, and what do you use?"
    options:
      - text: "A CNAME cannot coexist with the other records every zone apex has (SOA, NS), so use an alias record to the load balancer"
        correct: true
      - text: "CNAMEs only work for IPv6"
      - text: "Load balancers have no DNS name"
      - text: "An A record cannot hold a name"
    explanation: "The apex must carry SOA and NS records, and a CNAME may not share a name with other records. An alias record behaves like an A record that follows the target."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You are about to move a service to new IP addresses. The record has a 24 hour TTL. What should you do beforehand?"
    options:
      - text: "Lower the TTL well before the change, so resolvers refresh quickly, then raise it again afterwards"
        correct: true
      - text: "Raise the TTL so fewer resolvers ask"
      - text: "Delete the record during the move"
      - text: "Nothing, TTL does not matter"
    explanation: "Resolvers cache for the old TTL. The lower value must already be in effect for a full old-TTL period before the move."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A consumer crashes after receiving a message but before deleting it. What happens to the message?"
    options:
      - text: "It becomes visible again after the visibility timeout and is delivered again, so handlers must be idempotent"
        correct: true
      - text: "It is lost"
      - text: "It is deleted automatically"
      - text: "It moves to the dead-letter queue immediately"
    explanation: "Standard queues give at-least-once delivery. Redelivery after the timeout is the safety net, and duplicates are the price."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "One order event must reach billing, shipping and analytics, and new consumers will be added over time. Which design fits?"
    options:
      - text: "Publish to a topic and give each consumer its own queue subscription"
        correct: true
      - text: "One shared queue that all three consumers read"
      - text: "The producer calls each service directly"
      - text: "A cron job that copies a file"
    explanation: "With a shared queue each message goes to only one consumer. A topic copies it to every subscriber and the producer never learns who they are."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A bad release of a function goes live through an alias. What is the fastest safe rollback?"
    options:
      - text: "Point the alias back at the previous version"
        correct: true
      - text: "Delete the function and recreate it"
      - text: "Edit the code of the published version"
      - text: "Raise reserved concurrency"
    explanation: "Published versions are immutable and the alias is only a pointer, so moving it is instant and changes no code."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why is it risky to clean up by deleting every unattached volume?"
    options:
      - text: "Some are deliberately kept (for example training checkpoints or recovery copies); check a keep tag and ownership first"
        correct: true
      - text: "Volumes cannot be deleted"
      - text: "Deleting volumes raises the bill"
      - text: "Unattached volumes are free"
    explanation: "Unattached does not mean unused. Mark what must stay, and delete only what is verified idle."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "terraform plan -detailed-exitcode returns 2 right after a clean apply, with nothing edited in the code. What is the most likely cause?"
    options:
      - text: "The real resource was changed outside Terraform (drift)"
        correct: true
      - text: "The state file is too large"
      - text: "Exit code 2 means success"
      - text: "The provider version is too new"
    explanation: "Plan compares code, state and the real world. A pending change with unchanged code means the real world moved."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: an order service sends emails and updates stock inside the HTTP request, so checkout is slow and sometimes fails when the mail service is down. The monthly cloud bill also doubled and nobody knows which team caused it. Redesign it. Cover how you would decouple the work with a topic, queues and functions (retries, dead-letter queue, idempotency, concurrency limits, how a release and a rollback happen),
      how DNS and the load balancer present it under one name, how tagging and an audit would attribute and reduce cost, and how all of it is kept as Terraform code with drift detection. Name the resources, settings or commands you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: publish an order event to a topic, subscribe queues for email and stock with filter policies where useful, consumers as functions with an alias for releases and rollback, visibility timeout longer than the function timeout, a dead-letter queue with maxReceiveCount and an alarm on it, idempotent handlers because delivery is at-least-once, reserved concurrency to protect downstream systems; an alias record at the apex to the load balancer plus weighted records for a canary; a mandatory tag standard (Team, CostCenter, Env) enforced at creation, tagging-API and per-service audits of untagged resources, deleting verified-idle volumes and snapshots while respecting keep tags, cost reports grouped by tag; everything in Terraform with remote state, plan -detailed-exitcode in CI to detect drift, moved blocks and modules for refactoring. Extra credit for budgets and alerts, and for least-privilege function roles."
---
