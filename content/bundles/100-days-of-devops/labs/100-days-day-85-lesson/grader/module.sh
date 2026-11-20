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
