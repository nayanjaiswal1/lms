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
