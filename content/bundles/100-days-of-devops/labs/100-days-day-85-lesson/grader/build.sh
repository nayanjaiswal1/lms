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
