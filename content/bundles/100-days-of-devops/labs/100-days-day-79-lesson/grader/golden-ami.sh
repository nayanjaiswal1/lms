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

imgs = ec2.describe_images(Owners=["self"], Filters=[{"Name": "name", "Values": ["web-1-golden"]}])["Images"]
if len(imgs) != 1: fail("need exactly one image of your own named web-1-golden, found %d" % len(imgs))
ws = instances({"Name": "tag:Name", "Values": ["web-1"]})
if len(ws) != 1: fail("web-1 instance not found")
if imgs[0]["State"] != "available": fail("image is not available yet")
if tag(imgs[0], "SourceInstance") != ws[0]["InstanceId"]: fail("tag SourceInstance must be the instance id of web-1 (%s)" % ws[0]["InstanceId"])
PY
