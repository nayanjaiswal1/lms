---
kind: lesson
stable_key: 100-days/day-76/lesson
course: 100-days-of-devops
section: day-76-iam-policies
section_title: 'Day 76: IAM policies'
section_position: 91
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 76: Users, groups, roles and least-privilege policies'
estimated_minutes: 45
source:
  - original
---

Every action in a cloud account is a request that is allowed or refused by IAM, the identity and access management service. Today you work against moto, a local mock of the AWS API: the `aws` command-line tool in this lab is already pointed at it, so you can create users, groups, roles and policies safely. The API is the same one a real account uses, only the data is gone when moto stops.

If the lab was restarted and the commands fail to connect, start the mock again with `moto_server -H 127.0.0.1 -p 5566 &`. Its state lives in memory only.

## Identities: users, groups and keys

IAM has three kinds of identity. A **user** is a long-lived identity for a person or a script, a **group** is a named set of users, and a **role** is an identity that is assumed temporarily and has no password or key of its own. Permissions are attached to identities as **policies**, so the usual pattern is: put users in groups and attach policies to the group, so that access follows job function and is easy to review.

```bash
aws iam create-group --group-name ci-runners
aws iam create-user  --user-name ci-bot
aws iam add-user-to-group --group-name ci-runners --user-name ci-bot
aws iam create-access-key --user-name ci-bot
```

An **access key** is an id plus a secret for programmatic access. The secret is returned only when the key is created, so capture what you need then. The CLI can pick a field out of the answer: `--query AccessKey.AccessKeyId --output text` prints the bare id, ready for a file or a variable (this is JMESPath, the same idea as `jq`).

[[lab-task:1]]

## Policy documents and least privilege

A policy is a JSON document with a list of **statements**. Each statement says `Effect` (Allow or Deny), which `Action`s (API calls such as `s3:GetObject`) and which `Resource`s (ARNs, the unique names of things). The ARN of a bucket is `arn:aws:s3:::build-artifacts`; the objects in it are `arn:aws:s3:::build-artifacts/*`, and those are different resources, so a policy that lists objects and reads them needs both.

**Least privilege** means granting only the actions needed, on only the resources needed. The tempting shortcut is `"Action": "s3:*", "Resource": "*"`: it works on the first try and also lets the job delete every bucket and read every secret. Wildcards inside a name deserve the same suspicion: `build-artifacts*` also matches `build-artifacts-evil`.

A **managed policy** is a standalone, reusable object with an ARN; an **inline policy** is embedded in one user, group or role. Prefer managed policies for anything shared.

```bash
aws iam create-policy --policy-name ci-artifacts --policy-document file://ci-policy.json
aws iam attach-group-policy --group-name ci-runners --policy-arn arn:aws:iam::123456789012:policy/ci-artifacts
```

[[lab-task:2]]

## Roles, trust and explicit deny

A role has two documents. The **trust policy** (the assume-role policy) names who may become the role: a service such as `ec2.amazonaws.com`, another account, or a user. The **permissions policy** is what the role can do once assumed. Anything running on an instance then gets short-lived credentials from the role instead of a key pasted into a file.

How does AWS decide a request? It evaluates all applicable policies together: if any statement **explicitly denies** the request the answer is no, whatever else allows it. Otherwise, if some statement allows it, the answer is yes. If nothing mentions it, the request is **implicitly denied**. So "everything in the lake except `private/`" is one Allow on `data-lake/*` and one Deny on `data-lake/private/*`.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d76-q1", "type": "mcq",
    "prompt": "A role has one policy that allows s3:GetObject on every bucket and another that explicitly denies s3:GetObject on one bucket. What happens when it reads from that bucket?",
    "options": [
      {"id": "a", "text": "Denied: an explicit deny overrides any allow"},
      {"id": "b", "text": "Allowed: the broader policy wins"},
      {"id": "c", "text": "Allowed: the policy attached last wins"},
      {"id": "d", "text": "It depends on the alphabetical order of the policy names"}
    ],
    "correct": "a",
    "explanation": "Evaluation is not order based. Any applicable explicit Deny ends the decision; only without one does an Allow matter, and with neither the request is implicitly denied." },
  { "id": "d76-q2", "type": "mcq",
    "prompt": "A pipeline needs temporary AWS access from code running on a virtual machine. What is the safest design?",
    "options": [
      {"id": "a", "text": "Attach a role that the instance service may assume, so the code receives short-lived credentials"},
      {"id": "b", "text": "Create a user and write its access key into the image"},
      {"id": "c", "text": "Share one admin key between all pipelines"},
      {"id": "d", "text": "Make the bucket public so no credentials are needed"}
    ],
    "correct": "a",
    "explanation": "Roles hand out credentials that expire and are never stored in the image or repository, and the trust policy limits who can obtain them." }
] }
```
