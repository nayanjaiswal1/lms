---
kind: lesson
id_key: 100-days/day-79/lesson
course: 100-days-of-devops
section: day-79-compute
section_title: "Day 79: Compute"
section_position: 94
title: "Day 79: Launch instances, manage a fleet by tag, bake an image"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-79
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    # The platform team's network and four existing services (Env dev x2, prod x2).
    if [ "$(aws ec2 describe-instances --filters Name=tag:Seed,Values=1 --query 'length(Reservations)' --output text)" = 0 ]; then
      V=$(aws ec2 create-vpc --cidr-block 10.30.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=platform-vpc}]' --query Vpc.VpcId --output text)
      S=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.30.0.0/24 --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=platform-subnet}]' --query Subnet.SubnetId --output text)
      aws ec2 create-security-group --group-name platform-sg --description platform --vpc-id $V >/dev/null
      for spec in svc-1:dev svc-2:dev svc-3:prod svc-4:prod; do
        aws ec2 run-instances --image-id ami-785db401 --instance-type t3.micro --subnet-id $S \
          --tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=${spec%%:*}},{Key=Env,Value=${spec##*:}},{Key=Seed,Value=1}]" >/dev/null
      done
    fi
  tasks:
  - id_key: launch
    title: Launch an instance with the newest Ubuntu image and user data
    points: 25
    is_stateful: true
    description: |
      The platform team already created a VPC with the subnet `platform-subnet` and the security group `platform-sg` (see `aws ec2 describe-subnets`). Launch one instance there:

      - the AMI: the Ubuntu image with the newest name that moto offers (names start with `ubuntu/images/`; find it with `describe-images`, do not hard-code an id from a guess)
      - type `t3.micro`
      - subnet `platform-subnet`, security group `platform-sg`
      - tags `Name=web-1` and `Env=dev`
      - user data: the script you write in `/home/labuser/work/day-79/user-data.sh`. It must start with `#!/bin/bash` and write the text `web-1` to `/etc/hostname`.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      def instances(*flt):
          out = []
          for r in ec2.describe_instances(Filters=list(flt))["Reservations"]:
              out += [i for i in r["Instances"] if i["State"]["Name"] not in ("terminated", "shutting-down")]
          return out

      ud = open("/home/labuser/work/day-79/user-data.sh", "rb").read() if os.path.exists("/home/labuser/work/day-79/user-data.sh") else fail("user-data.sh not found")
      if not ud.startswith(b"#!/bin/bash") or b"web-1" not in ud or b"/etc/hostname" not in ud: fail("user-data.sh must start with #!/bin/bash and write web-1 to /etc/hostname")
      imgs = ec2.describe_images(Filters=[{"Name": "name", "Values": ["ubuntu/images/*"]}])["Images"]
      newest = sorted(imgs, key=lambda i: i["Name"])[-1]["ImageId"]
      ws = instances({"Name": "tag:Name", "Values": ["web-1"]})
      if len(ws) != 1: fail("need exactly one non-terminated instance tagged Name=web-1, found %d" % len(ws))
      i = ws[0]
      if i["ImageId"] != newest: fail("web-1 must use the newest Ubuntu image (%s), it uses %s" % (newest, i["ImageId"]))
      if i["InstanceType"] != "t3.micro": fail("instance type must be t3.micro")
      sub = ec2.describe_subnets(SubnetIds=[i["SubnetId"]])["Subnets"][0]
      if tag(sub, "Name") != "platform-subnet": fail("web-1 must run in platform-subnet")
      if "platform-sg" not in [g["GroupName"] for g in i["SecurityGroups"]]: fail("web-1 must use security group platform-sg")
      if tag(i, "Env") != "dev": fail("web-1 needs the tag Env=dev")
      import base64
      got = base64.b64decode(ec2.describe_instance_attribute(InstanceId=i["InstanceId"], Attribute="userData")["UserData"].get("Value", ""))
      if got != ud: fail("the user data stored on the instance is not the content of user-data.sh")
      PY
    hint_context: |
      Hint 1: Find the image: `aws ec2 describe-images --filters 'Name=name,Values=ubuntu/images/*' --query 'sort_by(Images,&Name)[-1].ImageId' --output text`. `sort_by` plus `[-1]` picks the newest name.
      Hint 2: The network: `aws ec2 describe-subnets --filters Name=tag:Name,Values=platform-subnet --query 'Subnets[0].SubnetId' --output text` and the same for `describe-security-groups --filters Name=group-name,Values=platform-sg`.
      Hint 3: `aws ec2 run-instances --image-id $AMI --instance-type t3.micro --subnet-id $S --security-group-ids $SG --user-data file://user-data.sh --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=web-1},{Key=Env,Value=dev}]'`.
    explanation_context: |
      `run-instances` is where the pieces of the last days come together: an image (what to boot), a type (how big), a subnet and security groups (where and who can reach it), tags (who owns it) and user data (a script the instance runs once at first boot, how cloud-init configures a server without logging in). Looking the image up by name instead of pasting an id is what keeps automation working when images are rebuilt. The check reads the instance back through the API, including the stored user data, which must equal your file byte for byte.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-79
      printf '#!/bin/bash\necho web-1 > /etc/hostname\n' > user-data.sh
      for i in $(aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query 'Reservations[].Instances[].InstanceId' --output text); do aws ec2 terminate-instances --instance-ids $i >/dev/null; done
      AMI=$(aws ec2 describe-images --filters 'Name=name,Values=ubuntu/images/*' --query 'sort_by(Images,&Name)[-1].ImageId' --output text)
      S=$(aws ec2 describe-subnets --filters Name=tag:Name,Values=platform-subnet --query 'Subnets[0].SubnetId' --output text)
      SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=platform-sg --query 'SecurityGroups[0].GroupId' --output text)
      aws ec2 run-instances --image-id $AMI --instance-type t3.micro --subnet-id $S --security-group-ids $SG --user-data file://user-data.sh \
        --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=web-1},{Key=Env,Value=dev}]' >/dev/null
  - id_key: stop-by-tag
    title: Stop every dev instance and nothing else
    points: 25
    is_stateful: true
    description: |
      Cost control for the evening: stop all instances that carry the tag `Env=dev` (the seeded `svc-1` and `svc-2`, and your `web-1`). The instances tagged `Env=prod` must keep running.

      Select the instances with a tag filter in a command, do not stop them one id at a time by guesswork: the check requires every `Env=dev` instance to be `stopped` and every `Env=prod` instance to be `running`.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      def instances(*flt):
          out = []
          for r in ec2.describe_instances(Filters=list(flt))["Reservations"]:
              out += [i for i in r["Instances"] if i["State"]["Name"] not in ("terminated", "shutting-down")]
          return out

      dev = instances({"Name": "tag:Env", "Values": ["dev"]})
      prod = instances({"Name": "tag:Env", "Values": ["prod"]})
      if len(dev) < 3 or len(prod) < 2: fail("expected at least 3 dev instances (svc-1, svc-2, web-1) and 2 prod instances")
      bad = [tag(i, "Name") for i in dev if i["State"]["Name"] != "stopped"]
      if bad: fail("still not stopped: " + ", ".join(bad))
      bad = [tag(i, "Name") for i in prod if i["State"]["Name"] != "running"]
      if bad: fail("prod instances must stay running, but these are not: " + ", ".join(bad))
      PY
    hint_context: |
      Hint 1: `aws ec2 describe-instances --filters Name=tag:Env,Values=dev Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text` lists the ids.
      Hint 2: Feed the list to `aws ec2 stop-instances --instance-ids $IDS`. Check what you got before running the stop.
      Hint 3: `IDS=$(aws ec2 describe-instances --filters Name=tag:Env,Values=dev Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text); aws ec2 stop-instances --instance-ids $IDS`.
    explanation_context: |
      Tags are the only scalable way to address cloud resources: a filter such as `tag:Env=dev` selects a fleet without anybody remembering ids, and the same convention drives cost reports and automation (day 84). The safe routine is select, read, act: print what the filter matches before you apply a destructive verb to it. A stopped instance stops costing for compute, but its disks and addresses are still billed; `terminate` is the irreversible one.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      IDS=$(aws ec2 describe-instances --filters Name=tag:Env,Values=dev Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text)
      [ -z "$IDS" ] || aws ec2 stop-instances --instance-ids $IDS >/dev/null
      IDS=$(aws ec2 describe-instances --filters Name=tag:Env,Values=prod Name=instance-state-name,Values=stopped --query 'Reservations[].Instances[].InstanceId' --output text)
      [ -z "$IDS" ] || aws ec2 start-instances --instance-ids $IDS >/dev/null
  - id_key: golden-ami
    title: Create a golden image from the stopped instance
    points: 25
    is_stateful: true
    description: |
      Create an image (AMI) from the instance `web-1` named `web-1-golden`, and tag the image with `SourceInstance=<the instance id of web-1>`. The check looks the instance up and compares the tag.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      def instances(*flt):
          out = []
          for r in ec2.describe_instances(Filters=list(flt))["Reservations"]:
              out += [i for i in r["Instances"] if i["State"]["Name"] not in ("terminated", "shutting-down")]
          return out

      imgs = ec2.describe_images(Owners=["self"], Filters=[{"Name": "name", "Values": ["web-1-golden"]}])["Images"]
      if len(imgs) != 1: fail("need exactly one image of your own named web-1-golden, found %d" % len(imgs))
      ws = instances({"Name": "tag:Name", "Values": ["web-1"]})
      if len(ws) != 1: fail("web-1 instance not found")
      if imgs[0]["State"] != "available": fail("image is not available yet")
      if tag(imgs[0], "SourceInstance") != ws[0]["InstanceId"]: fail("tag SourceInstance must be the instance id of web-1 (%s)" % ws[0]["InstanceId"])
      PY
    hint_context: |
      Hint 1: `aws ec2 create-image --instance-id ID --name web-1-golden` prints the new image id.
      Hint 2: Get the instance id with `aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 Name=instance-state-name,Values=stopped --query 'Reservations[0].Instances[0].InstanceId' --output text`.
      Hint 3: Tag the image: `aws ec2 create-tags --resources ami-... --tags Key=SourceInstance,Value=i-...`. Check with `aws ec2 describe-images --owners self`.
    explanation_context: |
      An AMI is a snapshot of a boot disk plus launch metadata. Baking a configured instance into an image ("golden image") makes fleets start fast and identical, at the price of images that go stale and must be rebuilt for each security patch. Imaging a stopped instance guarantees the filesystem is consistent; on a running one the service may take the snapshot in the middle of a write. Tags on images (source instance, build id, date) are what lets you find and expire them later.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      for a in $(aws ec2 describe-images --owners self --filters Name=name,Values=web-1-golden --query 'Images[].ImageId' --output text); do aws ec2 deregister-image --image-id $a; done
      I=$(aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 Name=instance-state-name,Values=stopped,running --query 'Reservations[].Instances[].InstanceId' --output text)
      A=$(aws ec2 create-image --instance-id $I --name web-1-golden --query ImageId --output text)
      aws ec2 create-tags --resources $A --tags Key=SourceInstance,Value=$I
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
