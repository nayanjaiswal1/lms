---
kind: lesson
id_key: 100-days/day-76/lesson
course: 100-days-of-devops
section: day-76-iam-policies
section_title: "Day 76: IAM policies"
section_position: 91
title: "Day 76: Users, groups, roles and least-privilege policies"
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
    D=/home/labuser/work/day-76
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 76 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
    The aws CLI already points there. Nothing here touches a real account.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: identity
    title: Create a user, a group and an access key
    points: 25
    is_stateful: true
    description: |
      Create the IAM group `ci-runners` and the user `ci-bot`, and make `ci-bot` a member of the group. Then create one access key for `ci-bot` and write only the access key id (nothing else, no JSON) to `/home/labuser/work/day-76/ci-bot.keyid`.

      Use `--query` and `--output text` to extract the id instead of copying it by hand.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      iam = c("iam")
      try:
          iam.get_group(GroupName="ci-runners")
          members = [u["UserName"] for u in iam.get_group(GroupName="ci-runners")["Users"]]
      except Exception: fail("group ci-runners not found")
      if "ci-bot" not in members: fail("ci-bot is not a member of ci-runners")
      keys = [k for k in iam.list_access_keys(UserName="ci-bot")["AccessKeyMetadata"] if k["Status"] == "Active"]
      if len(keys) != 1: fail("ci-bot needs exactly one active access key, found %d" % len(keys))
      try: kid = open("/home/labuser/work/day-76/ci-bot.keyid").read().strip()
      except Exception: fail("ci-bot.keyid not found")
      if kid != keys[0]["AccessKeyId"]: fail("ci-bot.keyid does not hold the real access key id")
      PY
    hint_context: |
      Hint 1: IAM objects are created with `aws iam create-group --group-name ...`, `create-user --user-name ...` and `add-user-to-group --group-name ... --user-name ...`.
      Hint 2: `aws iam create-access-key --user-name ci-bot` prints a JSON document; the id is at `.AccessKey.AccessKeyId`.
      Hint 3: `aws iam create-access-key --user-name ci-bot --query AccessKey.AccessKeyId --output text > /home/labuser/work/day-76/ci-bot.keyid`. A user can have at most two keys, so create only one.
    explanation_context: |
      IAM identities are users (long-lived people or bots), groups (a set of users that share permissions) and roles (assumed temporarily). Granting permissions to groups rather than to individual users keeps access reviewable. An access key is a credential pair; the secret is shown exactly once, which is why the id is extracted with `--query` at creation time. The check asks the API for the group membership and the key list, then compares the file to the real key id, so a made-up id fails.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      aws iam create-group --group-name ci-runners >/dev/null 2>&1 || true
      aws iam create-user --user-name ci-bot >/dev/null 2>&1 || true
      aws iam add-user-to-group --group-name ci-runners --user-name ci-bot
      for k in $(aws iam list-access-keys --user-name ci-bot --query 'AccessKeyMetadata[].AccessKeyId' --output text); do aws iam delete-access-key --user-name ci-bot --access-key-id $k; done
      aws iam create-access-key --user-name ci-bot --query AccessKey.AccessKeyId --output text > /home/labuser/work/day-76/ci-bot.keyid
  - id_key: least-privilege
    title: Write a least-privilege policy for the CI group
    points: 25
    is_stateful: true
    description: |
      The CI runners only publish and fetch build artifacts in the bucket `build-artifacts`. Write the policy document to `/home/labuser/work/day-76/ci-policy.json` so that members of `ci-runners` can:

      - read (`s3:GetObject`) and write (`s3:PutObject`) objects in `build-artifacts`
      - list (`s3:ListBucket`) that one bucket

      and nothing else. Create it as the managed policy `ci-artifacts` from the file and attach it to the group `ci-runners`.

      The check evaluates what `ci-bot` can really do, using the policy stored in the API, against actions and resources you have not seen.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      import re
      def _m(p, s, ci=False):
          rx = re.escape(p).replace(r"\*", ".*").replace(r"\?", ".")
          return re.fullmatch(rx, s, re.I if ci else 0) is not None
      def _l(x): return x if isinstance(x, list) else [x]
      def can(docs, action, res):
          allow = False
          for doc in docs:
              for st in _l(doc["Statement"]):
                  if "Condition" in st or any(k.startswith("Not") for k in st): continue
                  if not any(_m(a, action, True) for a in _l(st.get("Action", []))): continue
                  if not any(_m(r, res) for r in _l(st.get("Resource", []))): continue
                  if st["Effect"] == "Deny": return False
                  allow = True
          return allow
      iam = c("iam")
      def managed_docs(arns):
          out = []
          for a in arns:
              v = iam.get_policy(PolicyArn=a)["Policy"]["DefaultVersionId"]
              out.append(iam.get_policy_version(PolicyArn=a, VersionId=v)["PolicyVersion"]["Document"])
          return out
      def user_docs(u):
          arns = [p["PolicyArn"] for p in iam.list_attached_user_policies(UserName=u)["AttachedPolicies"]]
          docs = [iam.get_user_policy(UserName=u, PolicyName=n)["PolicyDocument"] for n in iam.list_user_policies(UserName=u)["PolicyNames"]]
          for g in iam.list_groups_for_user(UserName=u)["Groups"]:
              gn = g["GroupName"]
              arns += [p["PolicyArn"] for p in iam.list_attached_group_policies(GroupName=gn)["AttachedPolicies"]]
              docs += [iam.get_group_policy(GroupName=gn, PolicyName=n)["PolicyDocument"] for n in iam.list_group_policies(GroupName=gn)["PolicyNames"]]
          return docs + managed_docs(arns)
      def role_docs(r):
          arns = [p["PolicyArn"] for p in iam.list_attached_role_policies(RoleName=r)["AttachedPolicies"]]
          docs = [iam.get_role_policy(RoleName=r, PolicyName=n)["PolicyDocument"] for n in iam.list_role_policies(RoleName=r)["PolicyNames"]]
          return docs + managed_docs(arns)

      try: doc = json.load(open("/home/labuser/work/day-76/ci-policy.json"))
      except Exception: fail("ci-policy.json is missing or not valid JSON")
      try:
          docs = user_docs("ci-bot")
          arn = "arn:aws:iam::123456789012:policy/ci-artifacts"
          stored = managed_docs([arn])[0]
      except Exception: fail("ci-bot has no permissions from the managed policy ci-artifacts (create it and attach it to ci-runners)")
      if stored != doc: fail("the stored policy ci-artifacts differs from ci-policy.json")
      if arn not in [p["PolicyArn"] for p in iam.list_attached_group_policies(GroupName="ci-runners")["AttachedPolicies"]]: fail("ci-artifacts is not attached to ci-runners")
      B = "arn:aws:s3:::build-artifacts"
      yes = [("s3:GetObject", B + "/app/v1/app.tar"), ("s3:PutObject", B + "/cache/x"), ("s3:ListBucket", B)]
      no = [("s3:DeleteObject", B + "/app/v1/app.tar"), ("s3:GetObject", "arn:aws:s3:::other-bucket/x"), ("s3:PutObject", B + "-evil/x"),
            ("s3:ListBucket", "arn:aws:s3:::other-bucket"), ("s3:GetObject", B), ("s3:ListAllMyBuckets", "*"), ("iam:CreateUser", "*"), ("s3:PutBucketPolicy", B)]
      for a, r in yes:
          if not can(docs, a, r): fail("ci-bot should be allowed %s on %s" % (a, r))
      for a, r in no:
          if can(docs, a, r): fail("ci-bot is allowed %s on %s but should not be" % (a, r))
      PY
    hint_context: |
      Hint 1: A policy is `{"Version": "2012-10-17", "Statement": [ ... ]}`. Each statement has `Effect`, `Action`, `Resource`.
      Hint 2: Object actions (`GetObject`, `PutObject`) apply to object ARNs `arn:aws:s3:::build-artifacts/*`; `ListBucket` applies to the bucket ARN `arn:aws:s3:::build-artifacts` (no `/*`). Use two statements.
      Hint 3: `aws iam create-policy --policy-name ci-artifacts --policy-document file://ci-policy.json` prints the policy ARN; then `aws iam attach-group-policy --group-name ci-runners --policy-arn <arn>`. Avoid `s3:*` and `Resource: *`.
    explanation_context: |
      Least privilege means granting the specific actions on the specific resources a job needs. In S3 the resource type matters: `ListBucket` is a bucket-level action, object actions need the `/*` ARN, and a wildcard like `build-artifacts*` would also match the unrelated bucket `build-artifacts-evil`. Effective permissions are the union of what every attached policy allows, minus anything explicitly denied; everything not allowed is implicitly denied. The check applies exactly that rule to the policy stored in the API, so it fails a broad `s3:*` policy even though the happy path still works.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cat > /home/labuser/work/day-76/ci-policy.json <<'EOF'
      {
        "Version": "2012-10-17",
        "Statement": [
          {"Effect": "Allow", "Action": ["s3:GetObject", "s3:PutObject"], "Resource": "arn:aws:s3:::build-artifacts/*"},
          {"Effect": "Allow", "Action": "s3:ListBucket", "Resource": "arn:aws:s3:::build-artifacts"}
        ]
      }
      EOF
      A=arn:aws:iam::123456789012:policy/ci-artifacts
      aws iam detach-group-policy --group-name ci-runners --policy-arn $A >/dev/null 2>&1 || true
      aws iam delete-policy --policy-arn $A >/dev/null 2>&1 || true
      aws iam create-policy --policy-name ci-artifacts --policy-document file:///home/labuser/work/day-76/ci-policy.json >/dev/null
      aws iam attach-group-policy --group-name ci-runners --policy-arn $A
  - id_key: role-trust
    title: Build a role with a trust policy and an explicit deny
    points: 25
    is_stateful: true
    description: |
      Create the role `app-role` for EC2 instances. Its trust policy (who may assume the role) must allow only the service `ec2.amazonaws.com` to call `sts:AssumeRole`.

      Give the role a permissions policy (inline or managed) that lets it read every object in the bucket `data-lake` (`s3:GetObject`) except objects under the prefix `private/`, which must be protected by an explicit `Deny` statement. It must not be able to write.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      import re
      def _m(p, s, ci=False):
          rx = re.escape(p).replace(r"\*", ".*").replace(r"\?", ".")
          return re.fullmatch(rx, s, re.I if ci else 0) is not None
      def _l(x): return x if isinstance(x, list) else [x]
      def can(docs, action, res):
          allow = False
          for doc in docs:
              for st in _l(doc["Statement"]):
                  if "Condition" in st or any(k.startswith("Not") for k in st): continue
                  if not any(_m(a, action, True) for a in _l(st.get("Action", []))): continue
                  if not any(_m(r, res) for r in _l(st.get("Resource", []))): continue
                  if st["Effect"] == "Deny": return False
                  allow = True
          return allow
      iam = c("iam")
      def managed_docs(arns):
          out = []
          for a in arns:
              v = iam.get_policy(PolicyArn=a)["Policy"]["DefaultVersionId"]
              out.append(iam.get_policy_version(PolicyArn=a, VersionId=v)["PolicyVersion"]["Document"])
          return out
      def user_docs(u):
          arns = [p["PolicyArn"] for p in iam.list_attached_user_policies(UserName=u)["AttachedPolicies"]]
          docs = [iam.get_user_policy(UserName=u, PolicyName=n)["PolicyDocument"] for n in iam.list_user_policies(UserName=u)["PolicyNames"]]
          for g in iam.list_groups_for_user(UserName=u)["Groups"]:
              gn = g["GroupName"]
              arns += [p["PolicyArn"] for p in iam.list_attached_group_policies(GroupName=gn)["AttachedPolicies"]]
              docs += [iam.get_group_policy(GroupName=gn, PolicyName=n)["PolicyDocument"] for n in iam.list_group_policies(GroupName=gn)["PolicyNames"]]
          return docs + managed_docs(arns)
      def role_docs(r):
          arns = [p["PolicyArn"] for p in iam.list_attached_role_policies(RoleName=r)["AttachedPolicies"]]
          docs = [iam.get_role_policy(RoleName=r, PolicyName=n)["PolicyDocument"] for n in iam.list_role_policies(RoleName=r)["PolicyNames"]]
          return docs + managed_docs(arns)

      try: r = iam.get_role(RoleName="app-role")["Role"]
      except Exception: fail("role app-role not found")
      tp = r["AssumeRolePolicyDocument"]
      sts = _l(tp["Statement"])
      if len(sts) != 1: fail("the trust policy needs exactly one statement")
      st = sts[0]
      pr = st.get("Principal")
      if st.get("Effect") != "Allow" or "sts:AssumeRole" not in _l(st.get("Action")) or pr != {"Service": "ec2.amazonaws.com"} and pr != {"Service": ["ec2.amazonaws.com"]}:
          fail("the trust policy must allow only Service ec2.amazonaws.com to sts:AssumeRole")
      docs = role_docs("app-role")
      if not any(s["Effect"] == "Deny" for d in docs for s in _l(d["Statement"])): fail("no explicit Deny statement found")
      D = "arn:aws:s3:::data-lake/"
      for a, res in [("s3:GetObject", D + "reports/q1.csv"), ("s3:GetObject", D + "archive/2020/a.csv"), ("s3:GetObject", D + "privateer.txt")]:
          if not can(docs, a, res): fail("app-role should be allowed %s on %s" % (a, res))
      for a, res in [("s3:GetObject", D + "private/pii.csv"), ("s3:GetObject", D + "private/a/b/c"), ("s3:PutObject", D + "reports/q1.csv"),
                     ("s3:GetObject", "arn:aws:s3:::other/x"), ("s3:DeleteObject", D + "reports/q1.csv")]:
          if can(docs, a, res): fail("app-role must not be allowed %s on %s" % (a, res))
      PY
    hint_context: |
      Hint 1: The trust policy is the role's `AssumeRolePolicyDocument`: `Principal` is `{"Service": "ec2.amazonaws.com"}` and `Action` is `sts:AssumeRole`. `aws iam create-role --role-name app-role --assume-role-policy-document file://trust.json`.
      Hint 2: Attach permissions with `aws iam put-role-policy --role-name app-role --policy-name read-lake --policy-document file://perm.json`.
      Hint 3: Two statements: Allow `s3:GetObject` on `arn:aws:s3:::data-lake/*`, and Deny `s3:GetObject` on `arn:aws:s3:::data-lake/private/*`. An explicit Deny always beats an Allow.
    explanation_context: |
      A role has two policies with different jobs: the trust policy says who may assume it, the permissions policy says what the assumed role can do. Trusting `Principal: *` would let anyone assume the role, which is why the check requires exactly the EC2 service. For permissions, evaluation order is: an explicit Deny wins, otherwise an Allow permits, otherwise the request is implicitly denied. That is why the broad allow plus a narrow deny works, and why `privateer.txt` (which merely starts with the same letters) is still readable.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-76
      cat > trust.json <<'EOF'
      {"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Principal": {"Service": "ec2.amazonaws.com"}, "Action": "sts:AssumeRole"}]}
      EOF
      cat > perm.json <<'EOF'
      {"Version": "2012-10-17", "Statement": [
        {"Effect": "Allow", "Action": "s3:GetObject", "Resource": "arn:aws:s3:::data-lake/*"},
        {"Effect": "Deny", "Action": "s3:GetObject", "Resource": "arn:aws:s3:::data-lake/private/*"}
      ]}
      EOF
      for p in $(aws iam list-role-policies --role-name app-role --query 'PolicyNames[]' --output text 2>/dev/null); do aws iam delete-role-policy --role-name app-role --policy-name $p; done
      for p in $(aws iam list-attached-role-policies --role-name app-role --query 'AttachedPolicies[].PolicyArn' --output text 2>/dev/null); do aws iam detach-role-policy --role-name app-role --policy-arn $p; done
      aws iam delete-role --role-name app-role >/dev/null 2>&1 || true
      aws iam create-role --role-name app-role --assume-role-policy-document file://trust.json >/dev/null
      aws iam put-role-policy --role-name app-role --policy-name read-lake --policy-document file://perm.json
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

Real AWS offers `aws iam simulate-principal-policy` to test this; the moto mock does not implement it, so the check in this lab runs the same evaluation rules itself on the policies stored in the API.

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
