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
