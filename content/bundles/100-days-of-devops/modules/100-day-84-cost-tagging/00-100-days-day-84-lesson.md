---
kind: lesson
stable_key: 100-days/day-84/lesson
course: 100-days-of-devops
section: day-84-cost-tagging
section_title: 'Day 84: Cost and tagging'
section_position: 100
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 84: A tagging standard, bulk tagging and cleaning up idle resources'
estimated_minutes: 45
source:
  - original
---

Cloud bills grow quietly: a test volume nobody detached, a snapshot from a migration two years ago, a bucket whose owner left. Today you audit an account against a tagging standard, fix the tags in bulk, and delete what is idle, all against the local moto mock. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## A tagging standard and an honest audit

A **tag** is a key and a value attached to a resource. A **tagging standard** is the short list of keys every resource must have, written so that a script can check it. A common one: `Team` (who gets the bill and the page), `CostCenter` (which budget pays), `Env` (prod, dev), and optionally `Keep` or `ExpireOn` to protect or retire things. Keys are case sensitive and an empty value is the same as no value, so `team=ml` does not satisfy `Team`.

Two views exist for the audit. The per-service calls (`aws ec2 describe-instances`, `aws s3api list-buckets` plus `get-bucket-tagging`) list everything the service has. The **Resource Groups Tagging API** gives one view across services:

```bash
aws resourcegroupstaggingapi get-resources --resource-type-filters ec2:instance s3
aws resourcegroupstaggingapi get-resources --tag-filters Key=Team
aws resourcegroupstaggingapi get-tag-keys
```

It is built from tags, so a resource with no tags at all does not appear in it: the one thing you most need to find is the one thing it cannot show. Start from the inventory, then look up tags.

[[lab-task:1]]

## Bulk tagging and cost allocation

Fixing tags one resource at a time does not scale. EC2 takes many ids in one call, and `create-tags` merges: only the keys you pass are added or overwritten, the rest stay. `delete-tags` removes keys.

```bash
aws ec2 create-tags --resources i-0a i-0b --tags Key=Team,Value=data Key=CostCenter,Value=cc-300
aws ec2 delete-tags --resources i-0a --tags Key=team
```

S3 behaves differently: `put-bucket-tagging` replaces the entire tag set, so read it first and write it all back with your change. On real AWS `tag-resources` applies tags across services in one request; the mock used here supports only reads from that API, so use the per-service calls.

Why bother? **Cost allocation**: once the billing service is told which tag keys to use, the monthly cost report can be grouped by `Team` or `CostCenter`. Untagged spend lands in a bucket nobody owns, and a bill nobody owns is never reduced. Tags also drive automation, such as stopping every `Env=dev` instance at night (day 79).

[[lab-task:2]]

## Idle resources and cleanup

Storage and addresses cost money whether anything uses them or not. The usual suspects are volumes in the `available` state (not attached), snapshots past their retention, stopped instances that still hold volumes, load balancers with no targets, and unattached elastic IPs. Make the rule explicit and machine readable: a `Keep=true` tag means "a person decided, hands off" and an `ExpireOn` date on a snapshot is its retention policy.

```bash
aws ec2 describe-volumes --filters Name=status,Values=available \
      --query 'Volumes[].[VolumeId,Size,Tags]' --output json
aws ec2 delete-volume --volume-id vol-0123
aws ec2 describe-snapshots --filters Name=tag:Seed,Values=1
```

Delete by a rule, not by pasted ids, and default to keeping anything the rule does not clearly cover. Finally put a number on the result. A **budget** with an alert (for instance at 80 percent of the monthly limit, sent to the owning team) is the safety net for growth you did not plan; the cleanup you just did is what removes the waste that is already there.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d84-q1", "type": "mcq",
    "prompt": "You list resources with the Resource Groups Tagging API and find none without a Team tag. Can you conclude the account follows the standard?",
    "options": [
      {"id": "a", "text": "No: resources that have no tags at all do not appear in that API, so check the per-service inventory too"},
      {"id": "b", "text": "Yes: the API lists every resource in the account"},
      {"id": "c", "text": "Yes: untagged resources are deleted automatically"},
      {"id": "d", "text": "No: the API only lists resources in the default region of the CLI profile"}
    ],
    "correct": "a",
    "explanation": "The API is built from tags, so a resource with none is invisible. Start from the service inventory (describe or list calls) and look up each resource's tags." },
  { "id": "d84-q2", "type": "mcq",
    "prompt": "A bucket has the tags Name and Team. You run put-bucket-tagging with only CostCenter=cc-1. What does the bucket have afterwards?",
    "options": [
      {"id": "a", "text": "Only CostCenter: put-bucket-tagging replaces the whole tag set"},
      {"id": "b", "text": "Name, Team and CostCenter: tags are merged"},
      {"id": "c", "text": "Name and Team: the call is ignored for existing keys"},
      {"id": "d", "text": "The call fails because the bucket is already tagged"}
    ],
    "correct": "a",
    "explanation": "S3 replaces the set, unlike EC2 create-tags which merges. Read the current tags, change them, and write the complete set back." },
  { "id": "d84-q3", "type": "mcq",
    "prompt": "Which rule is the safest basis for an automated cleanup of unattached volumes?",
    "options": [
      {"id": "a", "text": "Delete available volumes unless they carry an explicit Keep tag, and log what was removed"},
      {"id": "b", "text": "Delete every volume that has not been written to this week"},
      {"id": "c", "text": "Delete volumes whose names contain test"},
      {"id": "d", "text": "Delete all volumes, then restore the ones people complain about"}
    ],
    "correct": "a",
    "explanation": "An explicit, tag-based exception lets a person protect data and lets the job be checked. Guessing from names or activity deletes things nobody agreed to delete." }
] }
```
