---
kind: lesson
id_key: 100-days/day-84/lesson
course: 100-days-of-devops
section: day-84-cost-tagging
section_title: "Day 84: Cost and tagging"
section_position: 100
title: "Day 84: A tagging standard, bulk tagging and cleaning up idle resources"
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
    D=/home/labuser/work/day-84
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    # A grown-up account: some resources follow the standard, most do not.
    if [ "$(aws ec2 describe-instances --filters Name=tag:Seed,Values=1 --query 'length(Reservations)' --output text)" = 0 ]; then
      inst() { aws ec2 run-instances --image-id ami-785db401 --instance-type "$1" --tag-specifications "ResourceType=instance,Tags=[$2]" --query 'Instances[0].InstanceId' --output text; }
      API=$(inst t3.micro '{Key=Name,Value=api-1},{Key=Env,Value=prod},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100},{Key=Seed,Value=1}')
      inst t3.micro '{Key=Name,Value=web-1},{Key=Env,Value=prod},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100},{Key=Seed,Value=1}' >/dev/null
      inst t3.micro '{Key=Name,Value=batch-1},{Key=Env,Value=dev},{Key=Seed,Value=1}' >/dev/null
      ML=$(inst t3.micro '{Key=Name,Value=ml-train-1},{Key=Env,Value=dev},{Key=team,Value=ml},{Key=Seed,Value=1}')
      aws ec2 create-tags --resources $ML --tags '[{"Key":"CostCenter","Value":""}]'
      MYS=$(aws ec2 run-instances --image-id ami-785db401 --instance-type t3.nano --query 'Instances[0].InstanceId' --output text)
      for b in "mf-logs-84:" "mf-data-84:{Key=Name,Value=mf-data-84},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100}" "mf-ml-84:{Key=Name,Value=mf-ml-84},{Key=Team,Value=ml}"; do
        aws s3api create-bucket --bucket "${b%%:*}" >/dev/null
        [ -n "${b#*:}" ] && aws s3api put-bucket-tagging --bucket "${b%%:*}" --tagging "TagSet=[${b#*:}]"
      done
      vol() { aws ec2 create-volume --availability-zone us-east-1a --size "$1" --tag-specifications "ResourceType=volume,Tags=[$2,{Key=Seed,Value=1}]" --query VolumeId --output text; }
      V=$(vol 20 '{Key=Name,Value=api-1-data},{Key=Team,Value=payments}')
      aws ec2 attach-volume --volume-id $V --instance-id $API --device /dev/sdf >/dev/null
      vol 50 '{Key=Name,Value=scratch-1}' >/dev/null
      vol 30 '{Key=Name,Value=tmp-restore}' >/dev/null
      vol 10 '{Key=Name,Value=old-batch-disk},{Key=Env,Value=dev}' >/dev/null
      vol 100 '{Key=Name,Value=ml-checkpoints},{Key=Team,Value=ml},{Key=Keep,Value=true}' >/dev/null
      snap() { aws ec2 create-snapshot --volume-id $V --tag-specifications "ResourceType=snapshot,Tags=[{Key=Name,Value=$1},{Key=ExpireOn,Value=$2}$3,{Key=Seed,Value=1}]" >/dev/null; }
      snap db-2024-01 2025-02-01 ''
      snap db-2024-06 2025-07-01 ''
      snap db-2026-09 2027-03-01 ''
      snap legal-hold-2024 2025-01-01 ',{Key=Keep,Value=true}'
      rm -f "$D/owners.csv"
      printf '%s\n' 'resource,team,cost_center' 'batch-1,data,cc-300' 'ml-train-1,ml,cc-200' "$MYS,platform,cc-900" 'mf-logs-84,platform,cc-900' 'mf-ml-84,ml,cc-200' > "$D/owners.csv"
      cp "$D/owners.csv" "$D/.orig/owners.csv"
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 84 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
    Tagging standard: every instance and bucket needs the keys Team and CostCenter (exact spelling, non-empty).
    owners.csv says who owns the resources that break the standard.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: audit
    title: Audit the account against the tagging standard
    points: 25
    is_stateful: true
    description: |
      The standard says every EC2 instance and every S3 bucket carries the tags `Team` and `CostCenter`, spelled exactly like that and with a non-empty value.

      Find every instance and bucket that breaks it and write them to `/home/labuser/work/day-84/untagged.txt`, one per line: the instance id (`i-...`) for an instance, the bucket name for a bucket. Do not list resources that comply.

      Watch out: the tagging API only lists resources that have at least one tag.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      ins = [i for r in ec2.describe_instances()["Reservations"] for i in r["Instances"]]
      def nm(i): return next((t["Value"] for t in i.get("Tags", []) if t["Key"] == "Name"), None)
      by = {nm(i): i["InstanceId"] for i in ins if nm(i)}
      mys = [i["InstanceId"] for i in ins if i["InstanceType"] == "t3.nano"]
      if len(mys) != 1 or not all(k in by for k in ("batch-1", "ml-train-1")): fail("the seeded account is damaged: reset the lab")
      want = {by["batch-1"], by["ml-train-1"], mys[0], "mf-logs-84", "mf-ml-84"}
      try: got = [l.strip() for l in open("/home/labuser/work/day-84/untagged.txt") if l.strip()]
      except Exception: fail("untagged.txt not found")
      if len(got) != len(set(got)): fail("untagged.txt lists a resource twice")
      miss = want - set(got); extra = set(got) - want
      if extra: fail("these comply with the standard or are not instances/buckets: %s" % ", ".join(sorted(extra)))
      if miss: fail("%d non-compliant resource(s) are missing from the list (hint: the tagging API does not show resources without tags, and key names are case sensitive)" % len(miss))
      PY
    hint_context: |
      Hint 1: `aws resourcegroupstaggingapi get-resources` shows resources and their tags, but never a resource that has no tags at all. Compare it with `aws ec2 describe-instances` and `aws s3api list-buckets`.
      Hint 2: Check each key and value: `team` is not `Team`, and `CostCenter` with an empty value does not count. A bucket without tags answers `get-bucket-tagging` with a NoSuchTagSet error.
      Hint 3: `aws ec2 describe-instances --query 'Reservations[].Instances[].[InstanceId,Tags]' --output json` lists instances with tags (null means none); loop over `aws s3api list-buckets --query 'Buckets[].Name' --output text` and call `aws s3api get-bucket-tagging --bucket NAME`. Five resources break the standard.
    explanation_context: |
      A tagging standard is only as good as the report that proves it. The Resource Groups Tagging API gives one view across services, but it is built from tags: a resource with none is invisible to it, which is the worst case for cost allocation. A complete audit therefore starts from the service inventory (describe or list calls) and looks up the tags of each item. Case matters (`team` and `Team` are different keys in AWS), and an empty value is a missing value for billing. The check pins the answer by the seeded names, so it cannot be satisfied by listing everything or by trusting only the tagging API.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      OUT=/home/labuser/work/day-84/untagged.txt
      : > $OUT
      aws ec2 describe-instances --output json | jq -r '.Reservations[].Instances[]
        | select(((.Tags // []) | map(select(.Value != "") | .Key) | (contains(["Team"]) and contains(["CostCenter"]))) | not) | .InstanceId' >> $OUT
      for b in $(aws s3api list-buckets --query 'Buckets[].Name' --output text); do
        aws s3api get-bucket-tagging --bucket $b --output json 2>/dev/null | jq -e '.TagSet | map(select(.Value != "") | .Key) | (contains(["Team"]) and contains(["CostCenter"]))' >/dev/null || echo $b >> $OUT
      done
  - id_key: bulk-tag
    title: Fix the tags in bulk from the owners list
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-84/owners.csv` says which team and cost center own each non-compliant resource (the first column is an instance name, an instance id or a bucket name). Bring all five resources up to the standard:

      - set `Team` and `CostCenter` to the values in the file
      - remove the wrongly spelled `team` key from `ml-train-1`
      - keep every other tag a resource already has (`Name`, `Env`, ...)
      - do not touch the resources that already comply

      Remember how S3 tagging works: writing tags to a bucket replaces its whole tag set.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, csv
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2"); s3 = c("s3")
      ins = [i for r in ec2.describe_instances()["Reservations"] for i in r["Instances"]]
      tg = lambda i: {t["Key"]: t["Value"] for t in i.get("Tags", [])}
      by = {tg(i).get("Name"): i for i in ins}
      byid = {i["InstanceId"]: i for i in ins}
      def btags(b):
          try: return {t["Key"]: t["Value"] for t in s3.get_bucket_tagging(Bucket=b)["TagSet"]}
          except Exception: return {}
      rows = list(csv.DictReader(open("/home/labuser/work/day-84/.orig/owners.csv")))
      if len(rows) != 5: fail("the seeded account is damaged: reset the lab")
      for r in rows:
          k = r["resource"]
          if k.startswith("i-"): t = tg(byid[k]) if k in byid else None
          elif k in by: t = tg(by[k])
          else: t = btags(k)
          if t is None: fail("%s no longer exists" % k)
          if t.get("Team") != r["team"] or t.get("CostCenter") != r["cost_center"]:
              fail("%s must have Team=%s and CostCenter=%s, found Team=%s CostCenter=%s" % (k, r["team"], r["cost_center"], t.get("Team"), t.get("CostCenter")))
          bad = [x for x in t if x.lower() in ("team", "costcenter") and x not in ("Team", "CostCenter")]
          if bad: fail("%s still has the wrongly spelled key %s" % (k, ", ".join(bad)))
      def has(t, want, who):
          for k, v in want.items():
              if t.get(k) != v: fail("%s lost its tag %s (found %r): tags it already had must be kept" % (who, k, t.get(k)))
      has(tg(by["batch-1"]), {"Name": "batch-1", "Env": "dev"}, "batch-1")
      has(tg(by["ml-train-1"]), {"Name": "ml-train-1", "Env": "dev"}, "ml-train-1")
      has(btags("mf-ml-84"), {"Name": "mf-ml-84"}, "mf-ml-84")
      full = {"Env": "prod", "Team": "payments", "CostCenter": "cc-100"}
      for n in ("api-1", "web-1"):
          if tg(by[n]) != dict(full, Name=n, Seed="1"): fail("%s already complied and must not be changed" % n)
      if btags("mf-data-84") != {"Name": "mf-data-84", "Team": "payments", "CostCenter": "cc-100"}: fail("mf-data-84 already complied and must not be changed")
      PY
    hint_context: |
      Hint 1: `aws ec2 create-tags --resources ID1 ID2 --tags Key=Team,Value=x Key=CostCenter,Value=y` tags several instances with one call. `aws ec2 delete-tags --resources ID --tags Key=team` removes one key.
      Hint 2: `create-tags` adds or overwrites only the keys you pass, so existing tags stay. The values differ per row of owners.csv, so loop over the file (`while IFS=, read -r res team cc; do ... done < <(tail -n +2 owners.csv)`).
      Hint 3: For a bucket, read the current tags first (`aws s3api get-bucket-tagging`), then write the full set back with `aws s3api put-bucket-tagging --bucket B --tagging 'TagSet=[{Key=Name,Value=B},{Key=Team,Value=T},{Key=CostCenter,Value=C}]'`. Instance names resolve with `aws ec2 describe-instances --filters Name=tag:Name,Values=batch-1 --query 'Reservations[].Instances[].InstanceId' --output text`.
    explanation_context: |
      Tagging is cheap to do and expensive to do wrongly. EC2 `create-tags` merges: only the keys you send change, so a bulk fix cannot erase the rest. S3 bucket tagging is a replace operation: `put-bucket-tagging` with two tags deletes the third, so you read the set, change it, and write it all back. The Resource Groups Tagging API (`tag-resources`) offers one call for many services on real AWS; the moto mock here does not implement it for EC2 or S3, so the per-service calls are the portable way. Once Team and CostCenter are on everything, cost allocation is a group-by on the billing tag: activate the keys as cost allocation tags in the billing console and the monthly report splits by team, which is what makes a bill actionable. The check reads the final tags and also proves that the compliant resources were left exactly as they were.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-84
      while IFS=, read -r res team cc; do
        case "$res" in
          i-*) id=$res ;;
          mf-*) id= ;;
          *) id=$(aws ec2 describe-instances --filters Name=tag:Name,Values=$res --query 'Reservations[].Instances[].InstanceId' --output text) ;;
        esac
        if [ -n "$id" ]; then
          aws ec2 create-tags --resources $id --tags Key=Team,Value=$team Key=CostCenter,Value=$cc
          aws ec2 delete-tags --resources $id --tags Key=team 2>/dev/null || true
        else
          set_json=$(aws s3api get-bucket-tagging --bucket $res --output json 2>/dev/null || echo '{"TagSet":[]}')
          new=$(echo "$set_json" | jq -c --arg n $res --arg t $team --arg c $cc '.TagSet | map(select(.Key != "Team" and .Key != "CostCenter")) | (if any(.[]; .Key == "Name") then . else . + [{Key:"Name",Value:$n}] end) + [{Key:"Team",Value:$t},{Key:"CostCenter",Value:$c}] | {TagSet: .}')
          aws s3api put-bucket-tagging --bucket $res --tagging "$new"
        fi
      done < <(tail -n +2 owners.csv)
  - id_key: idle
    title: Delete idle volumes and expired snapshots, keep what is protected
    points: 25
    is_stateful: true
    description: |
      Storage nobody uses still costs money. Clean up:

      - delete every EBS volume that is `available` (not attached to anything) **unless** it has the tag `Keep=true`
      - delete every snapshot tagged `Seed=1` whose `ExpireOn` date is before `2026-01-01`, **unless** it has the tag `Keep=true`
      - never touch attached volumes or snapshots that have not expired

      Then write the total size in GiB of the volumes you deleted (just the number) to `/home/labuser/work/day-84/saved-gb.txt`.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      vols = {}
      for v in ec2.describe_volumes(Filters=[{"Name": "tag:Seed", "Values": ["1"]}])["Volumes"]:
          vols[next(t["Value"] for t in v["Tags"] if t["Key"] == "Name")] = v
      for n in ("scratch-1", "tmp-restore", "old-batch-disk"):
          if n in vols: fail("volume %s is idle and unprotected, it must be deleted" % n)
      if "api-1-data" not in vols or vols["api-1-data"]["State"] != "in-use": fail("api-1-data is attached to a running instance and must be kept")
      if "ml-checkpoints" not in vols: fail("ml-checkpoints is tagged Keep=true and must not be deleted")
      if vols["ml-checkpoints"]["Size"] != 100: fail("ml-checkpoints changed")
      snaps = {}
      for s in ec2.describe_snapshots(Filters=[{"Name": "tag:Seed", "Values": ["1"]}])["Snapshots"]:
          snaps[next(t["Value"] for t in s["Tags"] if t["Key"] == "Name")] = s
      for n in ("db-2024-01", "db-2024-06"):
          if n in snaps: fail("snapshot %s expired before 2026-01-01 and must be deleted" % n)
      for n in ("db-2026-09", "legal-hold-2024"):
          if n not in snaps: fail("snapshot %s must be kept (not expired or protected by Keep=true)" % n)
      try: got = open("/home/labuser/work/day-84/saved-gb.txt").read().strip()
      except Exception: fail("saved-gb.txt not found")
      if got != "90": fail("saved-gb.txt holds %r: add up the sizes of the volumes you deleted" % got)
      PY
    hint_context: |
      Hint 1: `aws ec2 describe-volumes --filters Name=status,Values=available` lists volumes that are not attached. Look at each one's `Tags` and `Size` before deleting.
      Hint 2: One of the available volumes has `Keep=true`: leave it. `aws ec2 delete-volume --volume-id ID` and `aws ec2 delete-snapshot --snapshot-id ID` delete. For snapshots, filter with `Name=tag:Seed,Values=1` and compare the `ExpireOn` tag as text (dates in YYYY-MM-DD order alphabetically).
      Hint 3: Add up the sizes before you delete them: `aws ec2 describe-volumes --filters Name=status,Values=available --query 'Volumes[].[VolumeId,Size,Tags]' --output json | jq ...`. Three volumes (50, 30 and 10 GiB) qualify, so the file must contain 90.
    explanation_context: |
      Idle resources are the cheapest saving there is, but only when a rule decides what is idle. "Available" volumes are not attached to anything; an explicit `Keep` tag turns the decision over to a person, and a `ExpireOn` tag on snapshots makes the retention policy readable by a script instead of living in someone's head. A cleanup job must default to keeping: the check fails if the protected volume or the legal-hold snapshot disappears, even if every idle resource was removed. Record what you saved (here GiB) so the cleanup shows up as a number, and delete in a loop driven by the tags rather than by pasted ids. In a real account a budget with an alert (for example at 80 percent of the monthly limit) catches growth you did not plan; a tag-driven cleanup stops the waste that is already there.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-84
      IDLE=$(aws ec2 describe-volumes --filters Name=status,Values=available Name=tag:Seed,Values=1 --output json \
        | jq -c '[.Volumes[] | select((.Tags // []) | any(.Key == "Keep" and .Value == "true") | not) | {id: .VolumeId, size: .Size}]')
      TOTAL=$(echo "$IDLE" | jq '[.[].size] | add // 0')
      for id in $(echo "$IDLE" | jq -r '.[].id'); do aws ec2 delete-volume --volume-id $id; done
      [ "$TOTAL" -gt 0 ] && echo $TOTAL > saved-gb.txt
      for id in $(aws ec2 describe-snapshots --filters Name=tag:Seed,Values=1 --output json \
        | jq -r '.Snapshots[] | select((.Tags | any(.Key == "Keep" and .Value == "true") | not) and (.Tags | any(.Key == "ExpireOn" and .Value < "2026-01-01"))) | .SnapshotId'); do
        aws ec2 delete-snapshot --snapshot-id $id
      done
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
