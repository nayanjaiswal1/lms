---
kind: lesson
stable_key: 100-days/day-79/lesson
course: 100-days-of-devops
section: day-79-compute
section_title: 'Day 79: Compute'
section_position: 94
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 79: Launch instances, manage a fleet by tag, bake an image'
estimated_minutes: 45
source:
  - original
---

A virtual machine in the cloud is a request: boot this image, this big, in this network, with these tags. Today you launch one, manage a small fleet by tag, and turn a configured machine into a reusable image. The EC2 API is served by the local moto mock, so instances do not really boot (there is nothing to log in to), but every record the API keeps, from states to user data to images, behaves like the real thing. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## Images, types and run-instances

An instance combines an **AMI** (the machine image: boot disk and metadata), an **instance type** (vCPU and memory, such as `t3.micro`), a **subnet** and **security groups** (from day 78), a key pair or role for access, tags and optional **user data**.

```bash
aws ec2 describe-images --filters 'Name=name,Values=ubuntu/images/*' \
    --query 'sort_by(Images,&Name)[-1].[ImageId,Name]' --output text
aws ec2 run-instances --image-id ami-... --instance-type t3.micro --subnet-id subnet-... \
    --security-group-ids sg-... --user-data file://user-data.sh
```

**User data** is a script or cloud-init document handed to the instance at first boot: install packages, write config, join a cluster. It is stored with the instance and runs once, so changing it later does nothing for a machine that already booted. Never put secrets in it: anyone allowed to describe the instance can read it back.

`--query` takes a JMESPath expression; `sort_by(Images,&Name)[-1]` means "the item with the largest name". Looking an image up by a filter rather than hard-coding an id keeps scripts working after images are rebuilt.

[[lab-task:1]]

## Lifecycle and tags

An instance moves through `pending`, `running`, `stopping`, `stopped`, `shutting-down` and `terminated`. **Stop** keeps the instance and its disk (you pay for storage, not compute) and a stopped instance can be started again. **Terminate** deletes it for good.

**Tags** are free-form key/value labels such as `Env=dev`, `Owner=payments`. They are not decoration: IAM policies can use them as conditions, cost reports group by them, and scripts select by them.

```bash
aws ec2 describe-instances --filters Name=tag:Env,Values=dev Name=instance-state-name,Values=running \
    --query 'Reservations[].Instances[].[InstanceId,Tags[?Key==`Name`]|[0].Value]' --output text
```

Always read the list a filter produces before you pass it to `stop-instances` or `terminate-instances`: a typo in a filter that matches nothing means the verb runs on nothing, and a filter that is too wide means an outage.

[[lab-task:2]]

## Images and golden AMIs

`aws ec2 create-image --instance-id ID --name NAME` captures an instance's disks as a new AMI that you own. Starting new instances from it skips the install-and-configure steps, which is how autoscaling groups stay fast. The cost of a golden image is staleness: it contains yesterday's packages, so teams rebuild images on a schedule (with Packer or a pipeline) and expire old ones. Tag images with their source and build so you can tell them apart.

Stop the instance first when you can: the image then has a consistent filesystem. Images, like instances, are regional; copying an AMI to another region is an explicit step.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d79-q1", "type": "mcq",
    "prompt": "You edit the user data of an instance that has already booted and restart it. What do you expect?",
    "options": [
      {"id": "a", "text": "Nothing changes by default: user data ran at first boot, so you must re-create the instance (or configure cloud-init to run it again)"},
      {"id": "b", "text": "The new script always runs on every restart"},
      {"id": "c", "text": "The instance is replaced automatically"},
      {"id": "d", "text": "The AMI is rebuilt"}
    ],
    "correct": "a",
    "explanation": "User data is a first-boot input. Changing it later is only useful for new instances; treat servers as replaceable rather than hand-edited." },
  { "id": "d79-q2", "type": "mcq",
    "prompt": "Which statement about stop and terminate is correct?",
    "options": [
      {"id": "a", "text": "A stopped instance can be started again and keeps its disk; terminate deletes the instance"},
      {"id": "b", "text": "Both are reversible"},
      {"id": "c", "text": "A stopped instance costs the same as a running one"},
      {"id": "d", "text": "Terminate keeps the instance for 30 days"}
    ],
    "correct": "a",
    "explanation": "Stopping pauses compute billing but keeps the disk. Terminating releases the instance and, by default, its root disk." }
] }
```
