---
kind: lesson
id_key: 100-days/day-83/lesson
course: 100-days-of-devops
section: day-83-serverless
section_title: "Day 83: Serverless functions"
section_position: 99
title: "Day 83: Package a function, ship versions behind an alias, trigger it from a queue"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-83
    mkdir -p "$D/src" "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/src/handler.py" <<'EOF'
    import json
    import os


    def handle(event, context):
        bodies = [json.loads(r["body"]) for r in event.get("Records", [])]
        return {
            "queue": os.environ["QUEUE_NAME"],
            "processed": len(bodies),
            "total": sum(b.get("amount", 0) for b in bodies),
        }
    EOF
      cat > "$D/README.txt" <<'EOF'
    Day 83 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
    The mock stores functions but never runs them (no container runtime), so
    nothing here can be "invoked": the checks read what you configured and
    run your handler locally from the zip you built.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: function
    title: Package the handler and create the function with its role
    points: 25
    is_stateful: true
    description: |
      The handler source is in `/home/labuser/work/day-83/src/handler.py`. Build the deployment package `/home/labuser/work/day-83/function.zip` so that `handler.py` sits at the root of the archive (not inside a `src/` folder).

      Create the IAM role `orders-fn-role` whose trust policy lets only the service `lambda.amazonaws.com` assume it, then create the function `orders-fn` from the zip:

      - runtime `python3.12`, handler `handler.handle`
      - timeout 15 seconds, memory 256 MB
      - environment variables `QUEUE_NAME=orders` and `LOG_LEVEL=info`
      - execution role `orders-fn-role`

      The check compares the deployed code hash with your zip, then imports the handler named in the function configuration from that zip and calls it with a sample queue event.

      There is no `zip` command in this lab; `python3 -m zipfile -c` builds archives.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json, base64, hashlib, zipfile, importlib, random
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      def _l(x): return x if isinstance(x, list) else [x]
      iam = c("iam"); lam = c("lambda")
      try: role = iam.get_role(RoleName="orders-fn-role")["Role"]
      except Exception: fail("role orders-fn-role not found")
      sts = _l(role["AssumeRolePolicyDocument"]["Statement"])
      if len(sts) != 1 or sts[0].get("Effect") != "Allow" or "sts:AssumeRole" not in _l(sts[0].get("Action")) or _l(sts[0].get("Principal", {}).get("Service", [])) != ["lambda.amazonaws.com"] or set(sts[0].get("Principal", {})) != {"Service"}:
          fail("the trust policy of orders-fn-role must allow only Service lambda.amazonaws.com to sts:AssumeRole")
      try: cfg = lam.get_function(FunctionName="orders-fn")["Configuration"]
      except Exception: fail("function orders-fn not found")
      if cfg["Runtime"] != "python3.12": fail("runtime must be python3.12, found %s" % cfg["Runtime"])
      if cfg["Handler"] != "handler.handle": fail("handler must be handler.handle, found %s" % cfg["Handler"])
      if cfg["Timeout"] != 15 or cfg["MemorySize"] != 256: fail("timeout must be 15 and memory 256, found %s and %s" % (cfg["Timeout"], cfg["MemorySize"]))
      if cfg["Role"] != role["Arn"]: fail("the function must use the role orders-fn-role")
      env = cfg.get("Environment", {}).get("Variables", {})
      if env.get("QUEUE_NAME") != "orders" or env.get("LOG_LEVEL") != "info": fail("environment must contain QUEUE_NAME=orders and LOG_LEVEL=info, found %s" % env)
      Z = "/home/labuser/work/day-83/function.zip"
      try: raw = open(Z, "rb").read()
      except Exception: fail("function.zip not found in /home/labuser/work/day-83")
      if base64.b64encode(hashlib.sha256(raw).digest()).decode() != cfg["CodeSha256"]: fail("the deployed code is not the content of function.zip (upload this zip)")
      names = zipfile.ZipFile(Z).namelist()
      if "handler.py" not in names: fail("handler.py must be at the root of the zip, found %s" % names)
      if zipfile.ZipFile(Z).read("handler.py") != open("/home/labuser/work/day-83/src/handler.py", "rb").read(): fail("handler.py in the zip differs from src/handler.py")
      mod, fn = cfg["Handler"].split(".")
      sys.path.insert(0, Z)
      os.environ["QUEUE_NAME"] = env["QUEUE_NAME"]
      try:
          h = getattr(importlib.import_module(mod), fn)
      except Exception as e: fail("cannot import %s from the zip: %s" % (cfg["Handler"], e))
      amounts = [random.randint(1, 500) for _ in range(random.randint(3, 6))]
      ev = {"Records": [{"body": json.dumps({"amount": a})} for a in amounts]}
      try: out = h(ev, None)
      except Exception as e: fail("the handler raised %r" % e)
      if out != {"queue": "orders", "processed": len(amounts), "total": sum(amounts)}: fail("the handler returned %s" % out)
      PY
    hint_context: |
      Hint 1: A deployment package is an archive whose root holds the module. `cd src && python3 -m zipfile -c ../function.zip handler.py` puts `handler.py` at the top; zipping the `src` directory itself puts it one level too deep.
      Hint 2: The handler string is `<module file without .py>.<function name>`. Create the role with `aws iam create-role --role-name orders-fn-role --assume-role-policy-document file://trust.json`; the trust statement has `Principal: {"Service": "lambda.amazonaws.com"}` and `Action: sts:AssumeRole`.
      Hint 3: `aws lambda create-function --function-name orders-fn --runtime python3.12 --handler handler.handle --role ROLE_ARN --timeout 15 --memory-size 256 --zip-file fileb://function.zip --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}'`.
    explanation_context: |
      A function is code plus configuration plus an identity. The package is just a zip; the runtime finds your code by the handler string, so a zip with the file one folder too deep fails at the first invocation with an import error, not at deploy time. The execution role is what the function is allowed to do (here nothing yet), and its trust policy says who may assume it: only the Lambda service. The check hashes your zip and compares it with what is deployed, then loads the handler named in the configuration from that same zip and runs it, so neither a copied hash nor a stub archive passes. Timeout and memory are configuration you choose per function: memory also scales the CPU share, and the timeout matters again when a queue feeds the function.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-83
      rm -f function.zip
      (cd src && python3 -m zipfile -c ../function.zip handler.py)
      cat > trust.json <<'EOF'
      {"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Principal": {"Service": "lambda.amazonaws.com"}, "Action": "sts:AssumeRole"}]}
      EOF
      aws iam create-role --role-name orders-fn-role --assume-role-policy-document file://trust.json >/dev/null 2>&1 || true
      aws iam update-assume-role-policy --role-name orders-fn-role --policy-document file://trust.json
      ARN=$(aws iam get-role --role-name orders-fn-role --query Role.Arn --output text)
      if aws lambda get-function --function-name orders-fn >/dev/null 2>&1; then
        aws lambda update-function-code --function-name orders-fn --zip-file fileb://function.zip >/dev/null
        aws lambda update-function-configuration --function-name orders-fn --runtime python3.12 --handler handler.handle --role $ARN --timeout 15 --memory-size 256 --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
      else
        aws lambda create-function --function-name orders-fn --runtime python3.12 --handler handler.handle --role $ARN --timeout 15 --memory-size 256 --zip-file fileb://function.zip --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
      fi
  - id_key: versions
    title: Publish two versions and shift 10 percent of traffic with an alias
    points: 25
    is_stateful: true
    description: |
      Ship a change safely. The function must end with two published versions that differ in their configuration:

      - one version published while `LOG_LEVEL=info` (the current, stable behaviour)
      - one version published after you changed `LOG_LEVEL` to `debug` (the candidate)

      Then create the alias `live` on `orders-fn` that sends 90 percent of traffic to the stable version and 10 percent (`0.1`) to the candidate. `$LATEST` ends up with `LOG_LEVEL=debug`.

      Version numbers do not matter, what each version contains and where the alias points do.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      lam = c("lambda")
      try: latest = lam.get_function(FunctionName="orders-fn")["Configuration"]
      except Exception: fail("function orders-fn not found (do task 1 first)")
      if latest.get("Environment", {}).get("Variables", {}).get("LOG_LEVEL") != "debug": fail("$LATEST must have LOG_LEVEL=debug")
      try: al = lam.get_alias(FunctionName="orders-fn", Name="live")
      except Exception: fail("alias live not found on orders-fn")
      stable = al["FunctionVersion"]
      extra = al.get("RoutingConfig", {}).get("AdditionalVersionWeights", {})
      if stable == "$LATEST": fail("an alias that points at $LATEST moves with every code change: point it at a published version")
      if len(extra) != 1: fail("alias live needs exactly one additional version with a weight")
      cand, w = list(extra.items())[0]
      if cand == stable: fail("the candidate must be a different version from the stable one")
      if abs(w - 0.1) > 1e-9: fail("the candidate weight must be 0.1, found %s" % w)
      def lvl(v):
          return lam.get_function(FunctionName="orders-fn", Qualifier=v)["Configuration"].get("Environment", {}).get("Variables", {}).get("LOG_LEVEL")
      if lvl(stable) != "info": fail("the stable version %s must have been published with LOG_LEVEL=info, it has %s" % (stable, lvl(stable)))
      if lvl(cand) != "debug": fail("the candidate version %s must have been published with LOG_LEVEL=debug, it has %s" % (cand, lvl(cand)))
      PY
    hint_context: |
      Hint 1: `aws lambda publish-version --function-name orders-fn` freezes the CURRENT configuration and code into a numbered, immutable version. Change the environment first, publish again to get the second one.
      Hint 2: Order matters: set LOG_LEVEL=info (`update-function-configuration --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}'`), publish, then set debug, publish. Keep QUEUE_NAME in both, the environment is replaced as a whole.
      Hint 3: `aws lambda create-alias --function-name orders-fn --name live --function-version A --routing-config '{"AdditionalVersionWeights":{"B":0.1}}'` where A is the stable version number and B the candidate.
    explanation_context: |
      An unqualified function (`$LATEST`) is a moving target. A published version is a snapshot of code plus configuration that can never change, so it is what you can reason about, roll back to and point clients at. An alias is a stable name for a version: callers use `orders-fn:live` and you move the alias, not the callers. The routing configuration gives a weighted alias: 10 percent of invocations go to the candidate while 90 percent stay on the stable version, which is a canary release without any load balancer. Environment variables belong to the version, which is why the order of publish and change matters; the check reads each version's own configuration instead of trusting the alias name.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      aws lambda update-function-configuration --function-name orders-fn --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
      A=$(aws lambda publish-version --function-name orders-fn --query Version --output text)
      aws lambda update-function-configuration --function-name orders-fn --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=debug}' >/dev/null
      B=$(aws lambda publish-version --function-name orders-fn --query Version --output text)
      R="{\"AdditionalVersionWeights\":{\"$B\":0.1}}"
      if aws lambda get-alias --function-name orders-fn --name live >/dev/null 2>&1; then
        aws lambda update-alias --function-name orders-fn --name live --function-version $A --routing-config "$R" >/dev/null
      else
        aws lambda create-alias --function-name orders-fn --name live --function-version $A --routing-config "$R" >/dev/null
      fi
  - id_key: sqs-trigger
    title: Feed the alias from a queue with a dead-letter queue and a concurrency cap
    points: 25
    is_stateful: true
    description: |
      Orders arrive on a queue and the `live` alias processes them.

      - Create the queues `orders-dlq` and `orders-q`. On `orders-q` set the visibility timeout to at least six times the function timeout, and a redrive policy that moves a message to `orders-dlq` after 3 failed receives.
      - Give the role `orders-fn-role` a policy that lets it `sqs:ReceiveMessage`, `sqs:DeleteMessage` and `sqs:GetQueueAttributes` on `orders-q` and on nothing else.
      - Create an event source mapping from `orders-q` to the alias `orders-fn:live` with batch size 5.
      - Reserve concurrency 2 for `orders-fn`, so a flood of orders cannot use up every execution slot of the account.

      Note: the mock resolves an alias to its version when it stores the mapping, so the check accepts the alias or the version it currently points to, but never the bare function name.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json, re
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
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
      sqs = c("sqs"); lam = c("lambda"); iam = c("iam")
      def attrs(name):
          try:
              u = sqs.get_queue_url(QueueName=name)["QueueUrl"]
              return sqs.get_queue_attributes(QueueUrl=u, AttributeNames=["All"])["Attributes"]
          except Exception: fail("queue %s not found" % name)
      q, d = attrs("orders-q"), attrs("orders-dlq")
      try: cfg = lam.get_function(FunctionName="orders-fn")["Configuration"]
      except Exception: fail("function orders-fn not found (do task 1 first)")
      if int(q["VisibilityTimeout"]) < 6 * cfg["Timeout"]: fail("orders-q visibility timeout is %s, it must be at least 6 x the function timeout (%d)" % (q["VisibilityTimeout"], 6 * cfg["Timeout"]))
      rp = json.loads(q.get("RedrivePolicy", "{}") or "{}")
      if rp.get("deadLetterTargetArn") != d["QueueArn"] or int(rp.get("maxReceiveCount", 0)) != 3: fail("orders-q needs a redrive policy to orders-dlq with maxReceiveCount 3, found %s" % rp)
      docs = []
      for n in iam.list_role_policies(RoleName="orders-fn-role")["PolicyNames"]:
          docs.append(iam.get_role_policy(RoleName="orders-fn-role", PolicyName=n)["PolicyDocument"])
      for p in iam.list_attached_role_policies(RoleName="orders-fn-role")["AttachedPolicies"]:
          v = iam.get_policy(PolicyArn=p["PolicyArn"])["Policy"]["DefaultVersionId"]
          docs.append(iam.get_policy_version(PolicyArn=p["PolicyArn"], VersionId=v)["PolicyVersion"]["Document"])
      for a in ["sqs:ReceiveMessage", "sqs:DeleteMessage", "sqs:GetQueueAttributes"]:
          if not can(docs, a, q["QueueArn"]): fail("orders-fn-role must be allowed %s on orders-q" % a)
      for a, r in [("sqs:SendMessage", q["QueueArn"]), ("sqs:ReceiveMessage", d["QueueArn"]), ("sqs:DeleteMessage", d["QueueArn"]),
                   ("sqs:PurgeQueue", q["QueueArn"]), ("sqs:ReceiveMessage", "arn:aws:sqs:us-east-1:123456789012:other"), ("s3:GetObject", "arn:aws:s3:::any/key")]:
          if can(docs, a, r): fail("orders-fn-role is allowed %s on %s but should not be" % (a, r))
      al = lam.get_alias(FunctionName="orders-fn", Name="live")
      base = cfg["FunctionArn"].rsplit(":$LATEST", 1)[0]
      ok = {base + ":live", base + ":" + al["FunctionVersion"]}
      m = lam.list_event_source_mappings(EventSourceArn=q["QueueArn"])["EventSourceMappings"]
      if len(m) != 1: fail("orders-q needs exactly one event source mapping, found %d" % len(m))
      m = m[0]
      if m["FunctionArn"] not in ok: fail("the mapping must target the alias live of orders-fn, it targets %s" % m["FunctionArn"])
      if m["BatchSize"] != 5 or m["State"] not in ("Enabled", "Enabling"): fail("the mapping needs batch size 5 and to be enabled, found %s and %s" % (m["BatchSize"], m["State"]))
      rc = lam.get_function_concurrency(FunctionName="orders-fn").get("ReservedConcurrentExecutions")
      if rc != 2: fail("reserved concurrency of orders-fn must be 2, found %s" % rc)
      PY
    hint_context: |
      Hint 1: When a function fails on a batch, the messages become visible again after the visibility timeout. If that timeout is shorter than the function can run, the same message is processed twice at once, so the rule of thumb is six times the function timeout (15 s gives 90). `aws sqs create-queue --queue-name orders-q --attributes file://attrs.json` takes a JSON map where values are strings.
      Hint 2: The redrive policy is a JSON string inside the JSON: `{"RedrivePolicy": "{\"deadLetterTargetArn\":\"DLQ_ARN\",\"maxReceiveCount\":\"3\"}", "VisibilityTimeout": "90"}`. Get the ARN with `aws sqs get-queue-attributes --queue-url URL --attribute-names QueueArn`. The role policy is `aws iam put-role-policy`, with the queue ARN (not `*`) as the resource.
      Hint 3: `aws lambda create-event-source-mapping --function-name orders-fn:live --event-source-arn QUEUE_ARN --batch-size 5` and `aws lambda put-function-concurrency --function-name orders-fn --reserved-concurrent-executions 2`.
    explanation_context: |
      With a queue as the trigger Lambda polls for you: it reads batches, invokes the function and deletes the messages only when the function returns without error. Three settings keep that safe. The visibility timeout must outlast the function, or messages are handed out again while still being worked on. The dead-letter queue catches messages that keep failing after `maxReceiveCount` tries so one poison message cannot loop forever and can be inspected later. The role needs exactly the read, delete and attribute permissions on this one queue, nothing more, which is least privilege again (day 76). Reserved concurrency is both a guarantee (those slots are yours) and a ceiling (never more than 2 at once), protecting the account and whatever the function talks to, such as a database, from a burst. Pointing the mapping at an alias means a version change needs no change to the trigger.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      cd /home/labuser/work/day-83
      aws sqs create-queue --queue-name orders-dlq >/dev/null
      aws sqs create-queue --queue-name orders-q >/dev/null
      DU=$(aws sqs get-queue-url --queue-name orders-dlq --query QueueUrl --output text)
      QU=$(aws sqs get-queue-url --queue-name orders-q --query QueueUrl --output text)
      DA=$(aws sqs get-queue-attributes --queue-url $DU --attribute-names QueueArn --query Attributes.QueueArn --output text)
      QA=$(aws sqs get-queue-attributes --queue-url $QU --attribute-names QueueArn --query Attributes.QueueArn --output text)
      python3 - "$DA" > attrs.json <<'PY'
      import json, sys
      print(json.dumps({"VisibilityTimeout": "90", "RedrivePolicy": json.dumps({"deadLetterTargetArn": sys.argv[1], "maxReceiveCount": "3"})}))
      PY
      aws sqs set-queue-attributes --queue-url $QU --attributes file://attrs.json
      for p in $(aws iam list-role-policies --role-name orders-fn-role --query 'PolicyNames[]' --output text); do aws iam delete-role-policy --role-name orders-fn-role --policy-name $p; done
      cat > sqs-policy.json <<EOF
      {"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Action": ["sqs:ReceiveMessage", "sqs:DeleteMessage", "sqs:GetQueueAttributes"], "Resource": "$QA"}]}
      EOF
      aws iam put-role-policy --role-name orders-fn-role --policy-name sqs-read --policy-document file://sqs-policy.json
      for u in $(aws lambda list-event-source-mappings --event-source-arn $QA --query 'EventSourceMappings[].UUID' --output text); do aws lambda delete-event-source-mapping --uuid $u >/dev/null; done
      aws lambda create-event-source-mapping --function-name orders-fn:live --event-source-arn $QA --batch-size 5 >/dev/null
      aws lambda put-function-concurrency --function-name orders-fn --reserved-concurrent-executions 2 >/dev/null
---

A serverless function is code you hand to the cloud together with a small amount of configuration, and the platform decides where and when it runs. You pay for execution and the platform scales it. Today you build one in the local moto mock: package it, give it an identity, release it in a controlled way, and let a queue drive it. The mock stores everything but never executes a function, so the checks read the stored configuration and run your handler locally from the zip you built. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## The package, the handler and the role

A function has four parts: the **code** (a zip or a container image), the **runtime** that executes it (`python3.12`), the **handler**, and an **execution role**. The handler is a string `file.function`: `handler.handle` means "import `handler.py` from the package root and call `handle(event, context)`". The `event` is a JSON document that depends on the trigger, `context` carries metadata such as the remaining time. Most failures at this stage are packaging errors: the file is one folder too deep in the zip, or the string names the wrong function.

```bash
cd src && python3 -m zipfile -c ../function.zip handler.py   # handler.py at the root
aws lambda create-function --function-name orders-fn --runtime python3.12 \
    --handler handler.handle --role $ROLE_ARN --timeout 15 --memory-size 256 \
    --zip-file fileb://function.zip --environment 'Variables={QUEUE_NAME=orders}'
```

The **execution role** is the identity the function runs as. Its **trust policy** must name the Lambda service as the one allowed to assume it; its permission policies say what the code may do. Configuration such as the queue name travels in **environment variables**, so the same package can run in dev and prod. Memory is the only size knob and it also scales CPU; the timeout is the hard limit per invocation.

[[lab-task:1]]

## Versions and aliases

Every update of the code or configuration changes `$LATEST`. **Publishing** a version copies the current code and configuration into a numbered snapshot that can never change. An **alias** is a named pointer to a version (`live`, `staging`); clients call `orders-fn:live` and a release is just moving the pointer.

```bash
aws lambda publish-version --function-name orders-fn            # prints the new version number
aws lambda create-alias --function-name orders-fn --name live --function-version 3
aws lambda update-alias --function-name orders-fn --name live --function-version 4
```

An alias can also split traffic between two versions with `--routing-config '{"AdditionalVersionWeights":{"4":0.1}}'`: 90 percent of invocations keep going to version 3 and 10 percent test version 4. If error metrics look good you move the alias to 4 and clear the routing; if not, you remove the weight and nothing else needs to change. Never point production at `$LATEST`: it moves under your feet.

[[lab-task:2]]

## Queues, retries, failure and concurrency

A queue is the usual way to decouple a producer from a function. An **event source mapping** is a poller managed by Lambda: it reads messages in batches, invokes the function with the batch as `event["Records"]` and deletes the messages if the function succeeds. If it fails, the messages reappear after the queue's **visibility timeout** and are tried again.

- Set the visibility timeout well above the function timeout (six times is the common rule), or a slow invocation will see its messages delivered a second time.
- Attach a **dead-letter queue** with a `maxReceiveCount`. A message that fails that many times moves there instead of cycling forever, and you can inspect it. Handlers should also be **idempotent**, because delivery is at least once.
- The function role needs `ReceiveMessage`, `DeleteMessage` and `GetQueueAttributes` on that one queue.

**Concurrency** is how many invocations run at the same time. The account has a shared pool. **Reserved concurrency** sets aside a number of slots for one function and also caps it, which protects the function's dependencies from a flood and keeps one noisy function from starving the others.

```bash
aws lambda create-event-source-mapping --function-name orders-fn:live \
    --event-source-arn $QUEUE_ARN --batch-size 5
aws lambda put-function-concurrency --function-name orders-fn --reserved-concurrent-executions 2
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d83-q1", "type": "mcq",
    "prompt": "A queue triggers a function whose timeout is 60 seconds, but the queue's visibility timeout is 30 seconds. What can happen?",
    "options": [
      {"id": "a", "text": "A message still being processed becomes visible again and another invocation processes it, so the work is done twice"},
      {"id": "b", "text": "Lambda raises the visibility timeout to 60 seconds by itself"},
      {"id": "c", "text": "The function is stopped after 30 seconds"},
      {"id": "d", "text": "Nothing: the visibility timeout only matters for dead-letter queues"}
    ],
    "correct": "a",
    "explanation": "The message is hidden only for the visibility timeout. If the function is still running when it ends, the message is delivered again. Keep the queue's timeout comfortably above the function timeout." },
  { "id": "d83-q2", "type": "mcq",
    "prompt": "You want 5 percent of production traffic to try a new build while the rest stays on the old one, and to be able to undo it instantly. What do you use?",
    "options": [
      {"id": "a", "text": "Two published versions behind an alias with a weighted routing configuration; undo by removing the weight"},
      {"id": "b", "text": "Overwrite $LATEST and hope the tests were good enough"},
      {"id": "c", "text": "Create a second function and edit every client to call it"},
      {"id": "d", "text": "Lower the reserved concurrency to 5"}
    ],
    "correct": "a",
    "explanation": "Versions are immutable, the alias is the movable pointer and its routing config splits traffic. Reverting is a change of the alias, not of the callers or the code." }
] }
```
