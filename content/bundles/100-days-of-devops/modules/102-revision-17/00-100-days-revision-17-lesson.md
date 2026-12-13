---
kind: lesson
stable_key: 100-days/revision-17/lesson
course: 100-days-of-devops
section: revision-17
section_title: 'Revision & Test 17: days 81 to 85'
section_position: 102
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Revision 17: DNS, messaging, serverless, cost and Terraform (days 81 to 85)'
estimated_minutes: 15
source:
  - original
---

The second half of the Cloud block: naming, decoupling services with queues, running code without servers, keeping the bill honest and describing it all as code. Skim the recap, redo any lab you found slow, then take the test.

## Day 81: DNS

- A hosted zone holds record sets (name, type, TTL, value). A CNAME cannot sit at the zone apex; use an alias record, which points at an AWS resource's DNS name and hosted zone id and has no TTL of its own.
- Weighted records split traffic by weight and need a stable set identifier each; failover records need a health check on the primary. A low TTL speeds up change but raises query volume.

## Day 82: Queues and topics

- A queue holds messages until a consumer deletes them; the visibility timeout hides a message while it is being processed. After `maxReceiveCount` failed receives a message moves to the dead-letter queue.
- A topic fans one message out to every subscriber. Raw message delivery passes the body unchanged; a filter policy on the subscription decides which messages it gets.

## Day 83: Serverless

- A function is a package plus handler, runtime, role and environment. The role's trust policy lets the service assume it; its permissions should allow only what the function needs.
- Versions are immutable snapshots, an alias is a movable pointer to one. Point triggers at the alias so a release is an alias move and a rollback is moving it back. Reserved concurrency caps a function and protects its downstream.

## Day 84: Cost and tagging

- A tagging standard (required keys, allowed values, one spelling) makes cost attributable. Audit with the tagging API and the per-service calls: automation and reports only reach what is tagged.
- Idle resources (unattached volumes, stopped instances, old snapshots) cost money. Delete only what is provably unused; never what is marked to keep.

## Day 85: Terraform against the mock cloud

- The provider is pointed at a local endpoint with `endpoints {}` and `skip_*` flags; the code is the same as for a real account. `plan -detailed-exitcode`: 0 no change, 2 changes, 1 error.
- Drift (a manual change) shows in plan; `apply` puts the real thing back to the code. `moved` blocks refactor into modules without destroying anything.
