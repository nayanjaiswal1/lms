---
kind: lesson
id_key: 100-days/day-77/lesson
course: 100-days-of-devops
section: day-77-object-storage
section_title: "Day 77: Object storage"
section_position: 92
title: "Day 77: Buckets, versioning, sync, lifecycle and bucket policies"
position: 0
estimated_minutes: 50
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
    D=/home/labuser/work/day-77
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    if [ ! -e "$D/.seeded" ]; then
      mkdir -p "$D/site/css" "$D/site/js" "$D/site/img" "$D/.orig"
      printf '<!doctype html>\n<title>MindForge demo</title>\n<link rel="stylesheet" href="css/site.css">\n<h1>Hello from the bucket</h1>\n' > "$D/site/index.html"
      printf '<!doctype html>\n<title>About</title>\n<p>Static sites need no server.</p>\n' > "$D/site/about.html"
      printf '<!doctype html>\n<title>Draft</title>\n<p>Not ready to publish.</p>\n' > "$D/site/draft.html"
      printf 'body { font-family: sans-serif; margin: 2rem; }\n' > "$D/site/css/site.css"
      printf 'console.log("loaded");\n' > "$D/site/js/app.js"
      printf '<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>\n' > "$D/site/img/logo.svg"
      printf '{"release": "1", "feature_flags": {"search": false}}\n' > "$D/app.json"
      cp -a "$D/site" "$D/.orig/site"
      cp "$D/app.json" "$D/.orig/app.json"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: versioning
    title: Create a versioned bucket and publish two versions
    points: 25
    is_stateful: true
    description: |
      Create the bucket `mf-assets` and turn on versioning. Upload `/home/labuser/work/day-77/app.json` as the key `config/app.json`. Then change the value of `release` in the local file to a different number, edit nothing else, and upload it to the same key again.

      The bucket must end up with at least two stored versions of `config/app.json` that differ, and the newest one must be the current content of the local file.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      s3 = c("s3")
      try: s3.head_bucket(Bucket="mf-assets")
      except Exception: fail("bucket mf-assets not found")
      if s3.get_bucket_versioning(Bucket="mf-assets").get("Status") != "Enabled": fail("versioning is not Enabled on mf-assets")
      vs = [v for v in s3.list_object_versions(Bucket="mf-assets", Prefix="config/app.json").get("Versions", []) if v["Key"] == "config/app.json"]
      if len(vs) < 2: fail("config/app.json has %d version(s), need at least 2" % len(vs))
      body = lambda v: s3.get_object(Bucket="mf-assets", Key="config/app.json", VersionId=v["VersionId"])["Body"].read()
      latest = [v for v in vs if v["IsLatest"]][0]
      local = open("/home/labuser/work/day-77/app.json", "rb").read()
      if body(latest) != local: fail("the newest version is not the current local app.json")
      if not any(body(v) != body(latest) for v in vs): fail("all versions are identical: change the file between uploads")
      PY
    hint_context: |
      Hint 1: `aws s3 mb s3://mf-assets` creates a bucket (the `s3` command is the high-level interface). Versioning is a bucket setting: `aws s3api put-bucket-versioning --bucket mf-assets --versioning-configuration Status=Enabled`.
      Hint 2: Turn versioning on BEFORE the first upload, or the first object has the version id `null`. Upload with `aws s3 cp app.json s3://mf-assets/config/app.json`.
      Hint 3: Edit the local file (`sed -i 's/"release": "1"/"release": "2"/' app.json`) and `aws s3 cp` it again. See the history with `aws s3api list-object-versions --bucket mf-assets --prefix config/`.
    explanation_context: |
      A bucket is a flat namespace of keys; slashes in a key are only a naming convention. With versioning enabled every overwrite keeps the old object under its own version id, and a delete adds a delete marker instead of removing data, so mistakes can be undone. Versioning cannot be turned fully off afterwards, only suspended. The check lists the stored versions through the API and compares their bodies, so uploading the same file twice does not count.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-77
      cp .orig/app.json app.json
      aws s3 mb s3://mf-assets >/dev/null 2>&1 || true
      aws s3api put-bucket-versioning --bucket mf-assets --versioning-configuration Status=Enabled
      aws s3 cp app.json s3://mf-assets/config/app.json >/dev/null
      sed -i 's/"release": "[0-9]*"/"release": "2"/' app.json
      aws s3 cp app.json s3://mf-assets/config/app.json >/dev/null
  - id_key: sync
    title: Publish the site with sync and leave the draft out
    points: 25
    is_stateful: true
    description: |
      Copy the folder `/home/labuser/work/day-77/site` to the prefix `site/` of the bucket `mf-assets`, so that `site/index.html`, `site/css/site.css` and the other files appear with the same bytes. The file `draft.html` must NOT be published: it must not exist in the bucket under `site/`.

      Do not edit the files in `site/`; the check compares every uploaded object with the original files.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      import hashlib, os
      s3 = c("s3")
      root = "/home/labuser/work/day-77/.orig/site"
      want = {}
      for dp, _, fs in os.walk(root):
          for f in fs:
              p = os.path.join(dp, f)
              want["site/" + os.path.relpath(p, root)] = hashlib.md5(open(p, "rb").read()).hexdigest()
      want.pop("site/draft.html")
      try: objs = s3.list_objects_v2(Bucket="mf-assets", Prefix="site/").get("Contents", [])
      except Exception: fail("bucket mf-assets not found")
      got = {o["Key"]: o["ETag"].strip('"') for o in objs}
      if "site/draft.html" in got: fail("site/draft.html must not be in the bucket")
      for k, h in want.items():
          if k not in got: fail("missing object " + k)
          if got[k] != h: fail("object %s differs from the original file" % k)
      extra = set(got) - set(want)
      if extra: fail("unexpected objects: " + ", ".join(sorted(extra)))
      PY
    hint_context: |
      Hint 1: `aws s3 sync LOCAL_DIR s3://BUCKET/PREFIX/` copies only what changed. Paths below the folder become key suffixes.
      Hint 2: `aws s3 sync site s3://mf-assets/site --exclude draft.html` skips the draft. Add `--dryrun` first to see what would be copied.
      Hint 3: If the draft already got uploaded, `aws s3 rm s3://mf-assets/site/draft.html` removes it, or `sync --delete` makes the prefix mirror the folder.
    explanation_context: |
      `aws s3 cp` copies one thing; `aws s3 sync` makes a destination match a source by copying new and changed files (and, with `--delete`, removing files that are gone locally). `--exclude` and `--include` filters apply in order, and `--dryrun` prints the plan without doing it, which is the habit to build before any bulk operation. For small objects the S3 ETag is the MD5 of the content, which is how the check recognises your upload byte for byte.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-77
      aws s3 rm s3://mf-assets/site/ --recursive >/dev/null
      aws s3 sync site s3://mf-assets/site --exclude draft.html >/dev/null
  - id_key: lifecycle
    title: Add lifecycle rules
    points: 25
    is_stateful: true
    description: |
      Add a lifecycle configuration to `mf-assets` with two enabled rules:

      1. id `expire-logs`: objects under the prefix `logs/` expire (are deleted) 30 days after creation.
      2. id `trim-old-versions`: for the whole bucket, noncurrent versions (old versions) expire 14 days after they stop being current.

      Write your configuration JSON in `/home/labuser/work/day-77/lifecycle.json` and apply it.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      s3 = c("s3")
      try: rules = s3.get_bucket_lifecycle_configuration(Bucket="mf-assets")["Rules"]
      except Exception: fail("no lifecycle configuration on mf-assets")
      by = {r["ID"]: r for r in rules}
      a = by.get("expire-logs"); b = by.get("trim-old-versions")
      if not a or not b: fail("both rules expire-logs and trim-old-versions are required")
      pref = lambda r: r.get("Filter", {}).get("Prefix", r.get("Prefix", ""))
      if a["Status"] != "Enabled" or pref(a) != "logs/" or a.get("Expiration", {}).get("Days") != 30: fail("expire-logs must be Enabled, prefix logs/, Expiration Days 30")
      if b["Status"] != "Enabled" or pref(b) != "" or b.get("NoncurrentVersionExpiration", {}).get("NoncurrentDays") != 14: fail("trim-old-versions must be Enabled, apply to the whole bucket and use NoncurrentDays 14")
      if "Expiration" in b and b["Expiration"].get("Days"): fail("trim-old-versions must not expire current objects")
      try: json.load(open("/home/labuser/work/day-77/lifecycle.json"))
      except Exception: fail("lifecycle.json is missing or invalid")
      PY
    hint_context: |
      Hint 1: The document has a top-level `Rules` list. Each rule has `ID`, `Status`, a `Filter` (`{"Prefix": "logs/"}`, or `{}` for everything) and an action.
      Hint 2: Actions: `Expiration: {Days: 30}` for current objects, `NoncurrentVersionExpiration: {NoncurrentDays: 14}` for old versions.
      Hint 3: `aws s3api put-bucket-lifecycle-configuration --bucket mf-assets --lifecycle-configuration file://lifecycle.json`, then read it back with `get-bucket-lifecycle-configuration`.
    explanation_context: |
      Lifecycle rules are how storage cost and data retention are managed without a cron job: the service itself expires or moves objects after a number of days. A rule with an empty filter applies to everything, so putting a short `Expiration` there instead of under `logs/` would delete the whole bucket, which is exactly what the check looks for. With versioning on, `Expiration` on current objects adds a delete marker, and noncurrent rules are what actually reclaim the space of old versions.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-77
      cat > lifecycle.json <<'EOF'
      {"Rules": [
        {"ID": "expire-logs", "Status": "Enabled", "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 30}},
        {"ID": "trim-old-versions", "Status": "Enabled", "Filter": {}, "NoncurrentVersionExpiration": {"NoncurrentDays": 14}}
      ]}
      EOF
      aws s3api put-bucket-lifecycle-configuration --bucket mf-assets --lifecycle-configuration file://lifecycle.json
  - id_key: tls-policy
    title: Require TLS with a bucket policy
    points: 25
    is_stateful: true
    description: |
      Attach a bucket policy to `mf-assets` that denies every S3 action on the bucket and its objects when the request does not use TLS. That is one `Deny` statement for all principals, with the condition `Bool` `aws:SecureTransport` equal to `"false"`. Both the bucket ARN and the objects ARN (`/*`) must be covered.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      s3 = c("s3")
      try: pol = json.loads(s3.get_bucket_policy(Bucket="mf-assets")["Policy"])
      except Exception: fail("mf-assets has no bucket policy")
      L = lambda x: x if isinstance(x, list) else [x]
      for st in L(pol["Statement"]):
          if st.get("Effect") != "Deny": continue
          pr = st.get("Principal")
          if pr != "*" and pr != {"AWS": "*"}: continue
          if "s3:*" not in L(st.get("Action")): continue
          res = L(st.get("Resource"))
          if "arn:aws:s3:::mf-assets" not in res or "arn:aws:s3:::mf-assets/*" not in res: continue
          cond = st.get("Condition", {}).get("Bool", {})
          if str(cond.get("aws:SecureTransport")).lower() == "false": sys.exit(0)
      fail("no Deny statement for Principal *, s3:*, both bucket and object ARNs, with Bool aws:SecureTransport false")
      PY
    hint_context: |
      Hint 1: A bucket policy is a normal policy document plus `Principal`. Put it in a file and use `aws s3api put-bucket-policy --bucket mf-assets --policy file://policy.json`.
      Hint 2: `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` matches requests sent over plain HTTP.
      Hint 3: Resource is a list of two ARNs: `arn:aws:s3:::mf-assets` and `arn:aws:s3:::mf-assets/*`; Action is `s3:*`; Principal is `"*"`.
    explanation_context: |
      Unlike identity policies, which hang on a user or role, a bucket policy is a resource policy attached to the bucket and evaluated for every principal, including other accounts. The deny-unless-TLS pattern is a standard baseline because a Deny with a condition cannot be overridden by an Allow elsewhere. Note the direction: the condition describes the bad case (`SecureTransport` is false) and the effect is Deny, rather than an Allow when it is true, which would leave other access paths open.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-77
      cat > policy.json <<'EOF'
      {"Version": "2012-10-17", "Statement": [{
        "Sid": "DenyInsecureTransport", "Effect": "Deny", "Principal": "*", "Action": "s3:*",
        "Resource": ["arn:aws:s3:::mf-assets", "arn:aws:s3:::mf-assets/*"],
        "Condition": {"Bool": {"aws:SecureTransport": "false"}}
      }]}
      EOF
      aws s3api put-bucket-policy --bucket mf-assets --policy file://policy.json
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
