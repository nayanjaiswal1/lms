---
kind: lesson
id_key: 100-days/day-85/lesson
course: 100-days-of-devops
section: day-85-terraform-mock-cloud
section_title: "Day 85: Terraform against the mock cloud"
section_position: 101
title: "Day 85: Provision, repair and refactor cloud resources with Terraform"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-85
    mkdir -p "$D/stack"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 85: Terraform against moto, a local mock of the AWS API on 127.0.0.1:5566.
    Work in stack/. The aws provider is large: terraform commands take 15 to 30 seconds here.
    EOF
      cat > "$D/hand-edit.sh" <<'EOF'
    #!/bin/bash
    # Plays a colleague who changed things by hand in the console. Run it once, then deal with the fallout.
    set -e
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    Q=$(aws sqs get-queue-url --queue-name mf-dev-jobs --query QueueUrl --output text)
    aws s3api put-bucket-versioning --bucket mf-dev-data --versioning-configuration Status=Suspended
    aws sqs set-queue-attributes --queue-url "$Q" --attributes VisibilityTimeout=5
    echo "colleague was here" | aws s3 cp - s3://mf-dev-data/keep.txt >/dev/null
    echo "Done: versioning suspended, queue timeout lowered, keep.txt uploaded."
    EOF
      chmod +x "$D/hand-edit.sh"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: build
    title: Describe the mock cloud in Terraform and apply it
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-85/stack` write a Terraform configuration that builds, in the moto mock:

      - the `aws` provider pointed at moto: region `us-east-1`, the dummy keys `test`/`test`, the three `skip_` flags that stop it from looking for a real account, `s3_use_path_style`, and an explicit `endpoints` block for `s3` and `sqs` (`http://127.0.0.1:5566`). Do not rely on environment variables for the endpoint.
      - a string variable `env` with the default `dev`
      - the bucket `mf-<env>-data` with versioning `Enabled` (versioning is its own resource)
      - the queue `mf-<env>-jobs` with a visibility timeout of 60 seconds and the tag `Env` set to the environment
      - two outputs: `bucket` (the bucket name) and `queue_url`

      Build every name from `var.env`; no literal `mf-dev` in the configuration. Run `terraform init` and `terraform apply`. The aws provider is big, so each terraform command takes 15 to 30 seconds.

      The check reads the state Terraform wrote and asks the mock what really exists.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json, glob, re
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      D = "/home/labuser/work/day-85"; S = D + "/stack"
      try: st = json.load(open(S + "/terraform.tfstate"))
      except Exception: fail("no Terraform state yet: run terraform init and terraform apply in " + S)
      R = [(r.get("module", ""), r["type"], r["name"], i["attributes"]) for r in st.get("resources", []) if r.get("mode") == "managed" for i in r["instances"]]
      def of(t, mod=""): return [a for m, ty, n, a in R if ty == t and m == mod]
      def cfg(pat):
          out = []
          for f in sorted(glob.glob(pat)):
              out.append(re.sub(r"(?m)^\s*(#|//).*$", "", open(f).read()))
          return "\n".join(out)
      s3 = c("s3"); sqs = c("sqs")
      B = "mf-dev-data"
      def moto_checks():
          try: s3.head_bucket(Bucket=B)
          except Exception: fail("bucket " + B + " does not exist in the mock")
          if s3.get_bucket_versioning(Bucket=B).get("Status") != "Enabled": fail("versioning on " + B + " is not Enabled in the mock")
          try: q = sqs.get_queue_url(QueueName="mf-dev-jobs")["QueueUrl"]
          except Exception: fail("queue mf-dev-jobs does not exist in the mock")
          if sqs.get_queue_attributes(QueueUrl=q, AttributeNames=["VisibilityTimeout"])["Attributes"]["VisibilityTimeout"] != "60": fail("queue mf-dev-jobs does not have a visibility timeout of 60 in the mock")
          return q
      def state_checks(mod=""):
          bs = [a for a in of("aws_s3_bucket", mod) if a.get("bucket") == B]
          if not bs: fail("the state has no aws_s3_bucket for " + B + (" in " + mod if mod else ""))
          vs = [a for a in of("aws_s3_bucket_versioning", mod) if a.get("bucket") == B and a["versioning_configuration"][0]["status"] == "Enabled"]
          if not vs: fail("the state has no aws_s3_bucket_versioning with status Enabled for " + B + (" in " + mod if mod else ""))
          qs = [a for a in of("aws_sqs_queue") if a.get("name") == "mf-dev-jobs"]
          if not qs: fail("the state has no aws_sqs_queue named mf-dev-jobs")
          if qs[0].get("visibility_timeout_seconds") != 60: fail("the state records visibility_timeout_seconds " + str(qs[0].get("visibility_timeout_seconds")) + ", the queue must have 60")
          return qs[0]
      moto_checks()
      q = state_checks()
      t = (q.get("tags") or {})
      if t.get("Env") != "dev": fail("the queue needs the tag Env=dev (from var.env), the state has " + json.dumps(t))
      files = glob.glob(S + "/*.tf")
      if not files: fail("no .tf files in " + S)
      root = cfg(S + "/*.tf")
      if not re.search(r'variable\s+"env"', root) or "var.env" not in root: fail("declare variable env and build the names from var.env")
      if "mf-dev" in root: fail("do not hard-code the environment in a name: use var.env")
      if "endpoints" not in root or "5566" not in root: fail("the provider block must set endpoints for s3 and sqs explicitly (http://127.0.0.1:5566)")
      if not os.path.exists(S + "/.terraform.lock.hcl"): fail("run terraform init in " + S)
      o = st.get("outputs", {})
      if o.get("bucket", {}).get("value") != B: fail("output bucket must be " + B)
      if not str(o.get("queue_url", {}).get("value", "")).endswith("/mf-dev-jobs"): fail("output queue_url must be the URL of mf-dev-jobs")
      PY
    hint_context: |
      Hint 1: Put the provider in `providers.tf` (any file name works, Terraform reads every `.tf` file in the directory). The endpoints go in a nested block: `endpoints { s3 = "http://127.0.0.1:5566"  sqs = "http://127.0.0.1:5566" }`.
      Hint 2: `resource "aws_s3_bucket" "data" { bucket = "mf-${var.env}-data" }`, then `aws_s3_bucket_versioning` with `bucket = aws_s3_bucket.data.id` and `versioning_configuration { status = "Enabled" }`. The queue is `aws_sqs_queue` with `visibility_timeout_seconds = 60` and `tags = { Env = var.env }`.
      Hint 3: `output "bucket" { value = aws_s3_bucket.data.bucket }` and `output "queue_url" { value = aws_sqs_queue.jobs.url }`. Then `cd /home/labuser/work/day-85/stack && terraform init && terraform apply`.
    explanation_context: |
      Terraform talks to whatever the provider is told to talk to. The `endpoints` block, dummy keys and `skip_` flags redirect the real AWS provider to the mock and stop it from validating credentials or looking up an account id that does not exist; the same configuration pointed at a real account only differs in that block. The variable keeps one configuration usable for several environments, and referencing `aws_s3_bucket.data.id` from the versioning resource is what orders the two: Terraform builds a dependency graph from references. The check reads the state file, because the state is Terraform's record of what it manages, and compares it with the mock; a bucket created with the CLI is not in the state, so it fails.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      D=/home/labuser/work/day-85/stack
      cd "$D"
      cat > providers.tf <<'EOF'
      terraform {
        required_providers {
          aws = { source = "hashicorp/aws", version = "~> 5.70" }
        }
      }

      provider "aws" {
        region                      = "us-east-1"
        access_key                  = "test"
        secret_key                  = "test"
        skip_credentials_validation = true
        skip_metadata_api_check     = true
        skip_requesting_account_id  = true
        s3_use_path_style           = true
        endpoints {
          s3  = "http://127.0.0.1:5566"
          sqs = "http://127.0.0.1:5566"
        }
      }
      EOF
      cat > variables.tf <<'EOF'
      variable "env" {
        type    = string
        default = "dev"
      }
      EOF
      cat > main.tf <<'EOF'
      resource "aws_s3_bucket" "data" {
        bucket = "mf-${var.env}-data"
      }

      resource "aws_s3_bucket_versioning" "data" {
        bucket = aws_s3_bucket.data.id
        versioning_configuration {
          status = "Enabled"
        }
      }

      resource "aws_sqs_queue" "jobs" {
        name                       = "mf-${var.env}-jobs"
        visibility_timeout_seconds = 60
        tags                       = { Env = var.env }
      }
      EOF
      cat > outputs.tf <<'EOF'
      output "bucket" {
        value = aws_s3_bucket.data.bucket
      }

      output "queue_url" {
        value = aws_sqs_queue.jobs.url
      }
      EOF
      rm -f moved.tf
      terraform init -input=false -no-color >/dev/null
      # Anything made by hand outside the state would make the apply fail: clear it first.
      if ! terraform state list 2>/dev/null | grep -q '^aws_s3_bucket\.data$'; then
        aws s3 rb s3://mf-dev-data --force >/dev/null 2>&1 || true
        aws sqs delete-queue --queue-url "$(aws sqs get-queue-url --queue-name mf-dev-jobs --query QueueUrl --output text 2>/dev/null)" >/dev/null 2>&1 || true
      fi
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: drift
    title: Find and fix drift after a manual change
    points: 25
    is_stateful: true
    description: |
      A colleague changes things by hand. Simulate it: run `bash /home/labuser/work/day-85/hand-edit.sh`. It suspends versioning on the bucket, lowers the queue's visibility timeout and uploads a file `keep.txt` that must survive.

      Now use Terraform to find out what changed (`terraform plan` shows the difference between the configuration and reality) and bring the infrastructure back to what the configuration says. Do not fix it with the `aws` CLI, and do not change the configuration to match the manual edit: the configuration is the truth.

      The check requires the mock to match the configuration again, `keep.txt` to be still in the bucket, and Terraform's state to have been written after the manual change.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json, glob, re
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      D = "/home/labuser/work/day-85"; S = D + "/stack"
      try: st = json.load(open(S + "/terraform.tfstate"))
      except Exception: fail("no Terraform state yet: run terraform init and terraform apply in " + S)
      R = [(r.get("module", ""), r["type"], r["name"], i["attributes"]) for r in st.get("resources", []) if r.get("mode") == "managed" for i in r["instances"]]
      def of(t, mod=""): return [a for m, ty, n, a in R if ty == t and m == mod]
      def cfg(pat):
          out = []
          for f in sorted(glob.glob(pat)):
              out.append(re.sub(r"(?m)^\s*(#|//).*$", "", open(f).read()))
          return "\n".join(out)
      s3 = c("s3"); sqs = c("sqs")
      B = "mf-dev-data"
      def moto_checks():
          try: s3.head_bucket(Bucket=B)
          except Exception: fail("bucket " + B + " does not exist in the mock")
          if s3.get_bucket_versioning(Bucket=B).get("Status") != "Enabled": fail("versioning on " + B + " is not Enabled in the mock")
          try: q = sqs.get_queue_url(QueueName="mf-dev-jobs")["QueueUrl"]
          except Exception: fail("queue mf-dev-jobs does not exist in the mock")
          if sqs.get_queue_attributes(QueueUrl=q, AttributeNames=["VisibilityTimeout"])["Attributes"]["VisibilityTimeout"] != "60": fail("queue mf-dev-jobs does not have a visibility timeout of 60 in the mock")
          return q
      def state_checks(mod=""):
          bs = [a for a in of("aws_s3_bucket", mod) if a.get("bucket") == B]
          if not bs: fail("the state has no aws_s3_bucket for " + B + (" in " + mod if mod else ""))
          vs = [a for a in of("aws_s3_bucket_versioning", mod) if a.get("bucket") == B and a["versioning_configuration"][0]["status"] == "Enabled"]
          if not vs: fail("the state has no aws_s3_bucket_versioning with status Enabled for " + B + (" in " + mod if mod else ""))
          qs = [a for a in of("aws_sqs_queue") if a.get("name") == "mf-dev-jobs"]
          if not qs: fail("the state has no aws_sqs_queue named mf-dev-jobs")
          if qs[0].get("visibility_timeout_seconds") != 60: fail("the state records visibility_timeout_seconds " + str(qs[0].get("visibility_timeout_seconds")) + ", the queue must have 60")
          return qs[0]
      q = moto_checks()
      state_checks()
      try:
          o = s3.get_object(Bucket=B, Key="keep.txt")
      except Exception: fail("keep.txt is not in the bucket: run bash " + D + "/hand-edit.sh first, then look for the drift")
      if o["Body"].read().decode().strip() != "colleague was here": fail("keep.txt has unexpected content")
      if os.path.getmtime(S + "/terraform.tfstate") <= o["LastModified"].timestamp():
          fail("Terraform has not written its state since the manual change: plan, then apply, in " + S)
      PY
    hint_context: |
      Hint 1: `terraform plan` first refreshes the state from the mock, then compares with your files. Read what it says: it lists the attributes it will set back.
      Hint 2: `terraform apply` shows the same plan and then makes the change; confirm with `yes`, or pass `-auto-approve`.
      Hint 3: `terraform apply -refresh-only` would instead accept the manual values into the state, which is the opposite of what is wanted here. Plain `terraform apply` is the fix. Afterwards `terraform plan` must report no changes.
    explanation_context: |
      Drift is the gap between the declared configuration and the real infrastructure. Every plan starts with a refresh, which asks the provider for the current attributes, so a hand edit shows up as an in-place update that reverts it. You then choose a direction: apply to restore the configuration, or update the configuration (and apply) to adopt the change. `-refresh-only` records reality in the state without touching infrastructure, useful for reviewing drift but not for fixing it. Fixing drift with the CLI instead would leave the state unchanged and teach the team nothing about why the console edit was possible; the check therefore requires the state to have been written after the manual change. The uploaded `keep.txt` is not drift: Terraform does not manage objects, so it is left alone.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      D=/home/labuser/work/day-85
      bash "$D/hand-edit.sh" >/dev/null
      cd "$D/stack"
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: module
    title: Move the bucket into a module without recreating it
    points: 25
    is_stateful: true
    description: |
      The bucket now belongs to a reusable storage component. In the same `stack` directory create the module `modules/storage` with `variables.tf`, `main.tf` and `outputs.tf`. It takes the input variable `bucket_name` and contains the bucket and its versioning resource, and outputs `bucket`.

      In the root configuration replace the two resources with `module "storage"` (source `./modules/storage`, `bucket_name` built from `var.env`). The queue stays in the root. Keep the root output `bucket` working (read it from the module). Use `moved` blocks so that Terraform moves the two existing resources into the module instead of destroying them, then run `terraform init` and `terraform apply`.

      The bucket holds `keep.txt`; if the bucket were recreated that object would be gone.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json, glob, re
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      D = "/home/labuser/work/day-85"; S = D + "/stack"
      try: st = json.load(open(S + "/terraform.tfstate"))
      except Exception: fail("no Terraform state yet: run terraform init and terraform apply in " + S)
      R = [(r.get("module", ""), r["type"], r["name"], i["attributes"]) for r in st.get("resources", []) if r.get("mode") == "managed" for i in r["instances"]]
      def of(t, mod=""): return [a for m, ty, n, a in R if ty == t and m == mod]
      def cfg(pat):
          out = []
          for f in sorted(glob.glob(pat)):
              out.append(re.sub(r"(?m)^\s*(#|//).*$", "", open(f).read()))
          return "\n".join(out)
      s3 = c("s3"); sqs = c("sqs")
      B = "mf-dev-data"
      def moto_checks():
          try: s3.head_bucket(Bucket=B)
          except Exception: fail("bucket " + B + " does not exist in the mock")
          if s3.get_bucket_versioning(Bucket=B).get("Status") != "Enabled": fail("versioning on " + B + " is not Enabled in the mock")
          try: q = sqs.get_queue_url(QueueName="mf-dev-jobs")["QueueUrl"]
          except Exception: fail("queue mf-dev-jobs does not exist in the mock")
          if sqs.get_queue_attributes(QueueUrl=q, AttributeNames=["VisibilityTimeout"])["Attributes"]["VisibilityTimeout"] != "60": fail("queue mf-dev-jobs does not have a visibility timeout of 60 in the mock")
          return q
      def state_checks(mod=""):
          bs = [a for a in of("aws_s3_bucket", mod) if a.get("bucket") == B]
          if not bs: fail("the state has no aws_s3_bucket for " + B + (" in " + mod if mod else ""))
          vs = [a for a in of("aws_s3_bucket_versioning", mod) if a.get("bucket") == B and a["versioning_configuration"][0]["status"] == "Enabled"]
          if not vs: fail("the state has no aws_s3_bucket_versioning with status Enabled for " + B + (" in " + mod if mod else ""))
          qs = [a for a in of("aws_sqs_queue") if a.get("name") == "mf-dev-jobs"]
          if not qs: fail("the state has no aws_sqs_queue named mf-dev-jobs")
          if qs[0].get("visibility_timeout_seconds") != 60: fail("the state records visibility_timeout_seconds " + str(qs[0].get("visibility_timeout_seconds")) + ", the queue must have 60")
          return qs[0]
      moto_checks()
      for t in ("aws_s3_bucket", "aws_s3_bucket_versioning"):
          if of(t): fail("root level " + t + " is still in the state: it must live in module.storage")
      q = state_checks("module.storage")
      try:
          if s3.get_object(Bucket=B, Key="keep.txt")["Body"].read().decode().strip() != "colleague was here": fail("keep.txt changed")
      except Exception: fail("keep.txt is gone: the bucket was recreated instead of moved")
      root = cfg(S + "/*.tf"); mod = cfg(S + "/modules/storage/*.tf")
      if "resource" in re.findall(r'(?m)^\s*(resource)\s+"aws_s3_bucket', root): fail("the bucket resources still sit in the root configuration")
      if not re.search(r'module\s+"storage"', root): fail('the root configuration needs module "storage"')
      if not re.search(r'resource\s+"aws_s3_bucket"', mod) or not re.search(r'resource\s+"aws_s3_bucket_versioning"', mod): fail("modules/storage needs the bucket and versioning resources")
      if "mf-dev" in mod or "mf-dev" in root: fail("the name must come from a variable, not a literal")
      if st.get("outputs", {}).get("bucket", {}).get("value") != B: fail("root output bucket must still be " + B)
      if not re.search(r'(?m)^\s*variable\s+"bucket_name"', mod): fail("the module takes the name as the input variable bucket_name")
      PY
    hint_context: |
      Hint 1: A module is a directory of `.tf` files. Resources you move keep their local names (`data`); only their address changes to `module.storage.aws_s3_bucket.data`.
      Hint 2: `moved { from = aws_s3_bucket.data  to = module.storage.aws_s3_bucket.data }`, and the same for `aws_s3_bucket_versioning.data`. The module reads its name from `var.bucket_name`.
      Hint 3: A new `module` block needs `terraform init`. Then `terraform plan` should say "0 to add, 0 to change, 0 to destroy" apart from the moves; apply that.
    explanation_context: |
      A resource's identity in the state is its address. Moving it into a module changes the address, so without more information Terraform plans to destroy the old one and create a new one, which for a bucket with data would fail or lose data. A `moved` block tells Terraform that the object at the old address is the one at the new address, so the next apply only rewrites the state. `terraform state mv` does the same by hand, but a `moved` block is reviewed in the pull request and works for everyone who applies later. The module takes the name as an input so the same code serves other environments, and `module.storage.bucket` is how the root reads the output. A new `module` block must be installed with `terraform init` before the first plan.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      D=/home/labuser/work/day-85/stack
      cd "$D"
      mkdir -p modules/storage
      rm -f modules/storage/*.tf
      cat > modules/storage/variables.tf <<'EOF'
      variable "bucket_name" {
        type = string
      }
      EOF
      cat > modules/storage/main.tf <<'EOF'
      resource "aws_s3_bucket" "data" {
        bucket = var.bucket_name
      }

      resource "aws_s3_bucket_versioning" "data" {
        bucket = aws_s3_bucket.data.id
        versioning_configuration {
          status = "Enabled"
        }
      }
      EOF
      cat > modules/storage/outputs.tf <<'EOF'
      output "bucket" {
        value = aws_s3_bucket.data.bucket
      }
      EOF
      cat > main.tf <<'EOF'
      module "storage" {
        source      = "./modules/storage"
        bucket_name = "mf-${var.env}-data"
      }

      resource "aws_sqs_queue" "jobs" {
        name                       = "mf-${var.env}-jobs"
        visibility_timeout_seconds = 60
        tags                       = { Env = var.env }
      }

      moved {
        from = aws_s3_bucket.data
        to   = module.storage.aws_s3_bucket.data
      }

      moved {
        from = aws_s3_bucket_versioning.data
        to   = module.storage.aws_s3_bucket_versioning.data
      }
      EOF
      cat > outputs.tf <<'EOF'
      output "bucket" {
        value = module.storage.bucket
      }

      output "queue_url" {
        value = aws_sqs_queue.jobs.url
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
---

For ten days you drove the cloud API by hand. Terraform turns those calls into a file: you declare what should exist, and it works out the calls, in the right order, and remembers what it made. Today you point it at the moto mock from days 76 to 84, so everything is safe and local. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

The `aws` provider is a very large program, so every `terraform` command in this lab takes 15 to 30 seconds. That is normal here; run `plan` before `apply`, and read the output while you wait.

## Pointing the provider at the mock

The provider is configured like any other, with a few settings that matter only because the target is not real AWS. The mock accepts any credentials, so the provider must not try to validate them or look up an account id; and S3 needs path style addressing because there is no DNS name for `bucket.localhost`.

```hcl
provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true
  endpoints {
    s3  = "http://127.0.0.1:5566"
    sqs = "http://127.0.0.1:5566"
  }
}
```

`endpoints` rewrites the address of each service API. Declare it in the configuration instead of an environment variable and the file says where it points. The rest is ordinary: `variable` blocks make a configuration reusable, `resource` blocks declare objects, `output` blocks print results, and a reference such as `aws_s3_bucket.data.id` both fetches a value and tells Terraform to create the bucket first. In recent provider versions the bucket's versioning is a separate resource.

[[lab-task:1]]

## State and drift

Terraform keeps a **state file** (`terraform.tfstate` here) that records the real objects behind each resource block. A plan is computed in three steps: refresh the state from the provider, compare with the configuration, and list the difference. When someone changes an object outside Terraform, the next plan shows it: that is **drift**.

```bash
terraform plan        # refresh, compare, show what would change
terraform apply       # the same, then do it
terraform apply -refresh-only   # only update the state from reality
```

When you find drift you pick a direction. Apply to restore what the configuration says, or edit the configuration to adopt the new reality and apply. `-refresh-only` records reality in the state and changes nothing else, which is a review step, not a repair. Fixing it with the CLI instead hides the cause, because the state and the files were never involved. The habit that avoids most drift is to make every change through the configuration and treat the console as read only.

[[lab-task:2]]

## Modules and moved blocks

As a configuration grows you group resources into **modules**: a directory with its own variables, resources and outputs, called from the root with `module "name" { source = "./modules/name" ... }`. A module is how a team shares a tested building block. Its inputs are variables, and the root reads what it returns as `module.name.output_name`.

Moving existing resources into a module changes their address in the state from `aws_s3_bucket.data` to `module.storage.aws_s3_bucket.data`. To Terraform that looks like one object removed and another added, so unless you say otherwise the plan destroys and recreates, which for a bucket with data is a disaster. A `moved` block records the rename in code:

```hcl
moved {
  from = aws_s3_bucket.data
  to   = module.storage.aws_s3_bucket.data
}
```

The next apply rewrites the state and touches nothing real. Run `terraform init` after adding a `module` block, and read the plan before applying: a refactor should show no changes to infrastructure.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d85-q1", "type": "mcq",
    "prompt": "terraform plan shows that a queue attribute will be changed back, and you find out that a colleague raised it by hand during an incident because it fixed the problem. What is the right move?",
    "options": [
      {"id": "a", "text": "Decide which value is right: if the manual value is correct, put it in the configuration and apply; if not, apply to revert it"},
      {"id": "b", "text": "Always apply, because the configuration is always right"},
      {"id": "c", "text": "Run terraform apply -refresh-only so the plan goes quiet and leave the configuration alone"},
      {"id": "d", "text": "Delete the state file and start again"}
    ],
    "correct": "a",
    "explanation": "Drift is information. Sometimes the manual change was a real fix that belongs in code; sometimes it is a mistake to revert. Either way the end state is the configuration and reality agreeing. Refresh-only hides the difference without resolving it." },
  { "id": "d85-q2", "type": "mcq",
    "prompt": "You move two resources into a new module and run apply with no moved blocks. What does Terraform plan?",
    "options": [
      {"id": "a", "text": "Destroy the objects at the old addresses and create new ones at the module addresses"},
      {"id": "b", "text": "Nothing, because the configuration describes the same infrastructure"},
      {"id": "c", "text": "Only rename the objects in the cloud"},
      {"id": "d", "text": "An error, because modules cannot hold resources that already exist"}
    ],
    "correct": "a",
    "explanation": "Identity is the address, not the contents. Without a moved block (or terraform state mv) the old address has no configuration and the new one has no state, so one is destroyed and the other created." }
] }
```
