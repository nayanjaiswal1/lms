---
kind: lesson
stable_key: 100-days/revision-16/lesson
course: 100-days-of-devops
section: revision-16
section_title: 'Revision & Test 16: days 76 to 80'
section_position: 96
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Revision 16: IAM, storage, networking, compute and load balancing (days 76 to 80)'
estimated_minutes: 15
source:
  - original
---

The first half of the Cloud block: who may do what, where data lives, how the network is cut up, how servers are launched and how traffic reaches them. Skim the recap, redo any lab you found slow, then take the test.

## Day 76: IAM

- Users are long-lived identities, groups collect users, roles are assumed and give short-lived credentials. Attach policies to groups and roles, not to individual users.
- A statement has `Effect`, `Action`, `Resource`. Evaluation: an explicit Deny always wins, otherwise an Allow permits, otherwise the request is implicitly denied. Least privilege means specific actions on specific ARNs; `ListBucket` takes the bucket ARN, object actions take `bucket/*`.
- A role has two documents: the trust policy (who may assume it) and the permissions policy (what it can do).

## Day 77: Object storage

- Buckets hold objects addressed by key; the "folders" are only key prefixes. Versioning keeps every overwrite; a delete adds a delete marker.
- `aws s3 sync` copies only differences and takes `--exclude` / `--delete`. Lifecycle rules expire current objects by prefix and noncurrent versions by age.
- A bucket policy that denies when `aws:SecureTransport` is `false` forces TLS; it needs both the bucket ARN and the `/*` object ARN.

## Day 78: Networking

- A VPC is a private address range; subnets are slices of it inside one zone. A subnet is public only because its route table sends `0.0.0.0/0` to an internet gateway.
- Security groups are stateful allow lists attached to instances. Referencing another group as the source (`web-sg` to `db-sg`) follows instances as they come and go, an address range does not.

## Day 79: Compute

- An instance is an AMI plus a type, a subnet, security groups, tags and user data. Look the newest image up by query instead of hard-coding an id.
- Select by tag filter for bulk actions. A golden AMI is created from a stopped or quiesced instance and tagged with its source.

## Day 80: Load balancers

- An ALB has listeners (port and protocol), each with a default action and ordered rules; a target group holds backends and a health check. Lowest priority number matching first wins.
- Use two or more zones. The balancer's security group is the public door, instances accept traffic only from it.
