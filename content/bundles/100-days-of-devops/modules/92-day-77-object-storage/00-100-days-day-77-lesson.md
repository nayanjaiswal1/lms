---
kind: lesson
stable_key: 100-days/day-77/lesson
course: 100-days-of-devops
section: day-77-object-storage
section_title: 'Day 77: Object storage'
section_position: 92
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 77: Buckets, versioning, sync, lifecycle and bucket policies'
estimated_minutes: 50
source:
  - original
---

Object storage is where a surprising amount of infrastructure keeps its state: build artifacts, backups, static sites, logs, Terraform state. Amazon S3 is the reference design and almost every other cloud copies its API. Today you work with it through moto, the local mock that the `aws` command is already pointed at. If a command cannot connect after a lab restart, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## Buckets, keys and versioning

A **bucket** is a container with a globally unique name; an **object** is a key (a string such as `config/app.json`) plus bytes plus metadata. There are no real directories: the `/` in a key is just a character, and tools show it as a folder by grouping on a **prefix**.

```bash
aws s3 mb s3://mf-assets                      # make bucket
aws s3 cp app.json s3://mf-assets/config/     # upload
aws s3 ls s3://mf-assets --recursive
aws s3api put-bucket-versioning --bucket mf-assets --versioning-configuration Status=Enabled
```

There are two command families. `aws s3` is the convenient layer (`cp`, `mv`, `rm`, `ls`, `sync`); `aws s3api` maps one to one to API operations and exposes every setting. With **versioning** on, overwriting a key stores a new version and deleting adds a delete marker, so accidents are reversible; the price is that old versions keep costing storage until a lifecycle rule removes them.

[[lab-task:1]]

## Syncing a directory

Publishing a folder object by object is slow and error-prone. `aws s3 sync SRC DEST` compares both sides and transfers only the difference.

```bash
aws s3 sync site s3://mf-assets/site --dryrun            # show the plan
aws s3 sync site s3://mf-assets/site --exclude "*.tmp"   # copy
aws s3 sync site s3://mf-assets/site --delete            # also remove remote files that are gone locally
```

`--delete` is powerful and the usual way to wipe a production prefix by pointing sync at the wrong folder, so run `--dryrun` first. To check that bytes really arrived, compare the object ETag with the MD5 of the file: for objects uploaded in one piece they are equal.

[[lab-task:2]]

## Lifecycle rules

Storage that nobody cleans up grows forever. A **lifecycle configuration** is a list of rules evaluated by the service daily. A rule has a filter (a prefix, a tag or nothing for the whole bucket) and actions: expire current objects after N days, expire noncurrent versions after N days, abort stale multipart uploads, or transition objects to a cheaper storage class.

```json
{"Rules": [{"ID": "expire-logs", "Status": "Enabled",
            "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 30}}]}
```

Be exact with the filter. A rule with an empty filter and a short expiry applies to every object in the bucket.

[[lab-task:3]]

## Bucket policies and public access

A **bucket policy** is a resource policy: a policy document that lives on the bucket and includes a `Principal` (who the statement is about). It is how you grant another account access, or enforce rules for everybody, for example refusing any request that is not encrypted in transit.

```json
{"Effect": "Deny", "Principal": "*", "Action": "s3:*",
 "Resource": ["arn:aws:s3:::BUCKET", "arn:aws:s3:::BUCKET/*"],
 "Condition": {"Bool": {"aws:SecureTransport": "false"}}}
```

In a real account also keep **Block Public Access** switched on; the vast majority of S3 data leaks are buckets that were made public by accident.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d77-q1", "type": "mcq",
    "prompt": "A versioned bucket receives `aws s3 rm s3://bucket/report.csv`. What is true afterwards?",
    "options": [
      {"id": "a", "text": "A delete marker hides the key, but earlier versions still exist and can be restored"},
      {"id": "b", "text": "All versions of the key are permanently deleted"},
      {"id": "c", "text": "The bucket becomes unversioned"},
      {"id": "d", "text": "Nothing; deletes are ignored on versioned buckets"}
    ],
    "correct": "a",
    "explanation": "Without a version id, a delete on a versioned bucket only adds a delete marker. Removing a specific version id is the permanent operation." },
  { "id": "d77-q2", "type": "mcq",
    "prompt": "A lifecycle rule has an empty filter and Expiration Days 7. Which objects does it expire?",
    "options": [
      {"id": "a", "text": "Every object in the bucket, 7 days after it was created"},
      {"id": "b", "text": "None, an empty filter matches nothing"},
      {"id": "c", "text": "Only objects whose key starts with a slash"},
      {"id": "d", "text": "Only objects older than 7 versions"}
    ],
    "correct": "a",
    "explanation": "An empty filter means the whole bucket. Scope retention rules with a prefix or tag, and test them on a copy first." }
] }
```
