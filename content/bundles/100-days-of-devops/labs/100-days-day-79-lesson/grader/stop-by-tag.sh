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
