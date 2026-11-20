export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
ec2 = c("ec2")
vs = ec2.describe_vpcs(Filters=[{"Name": "cidr", "Values": ["10.20.0.0/16"]}])["Vpcs"]
tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
vs = [v for v in vs if tag(v, "Name") == "mf-vpc"]
if len(vs) != 1: fail("need exactly one VPC 10.20.0.0/16 tagged Name=mf-vpc, found %d" % len(vs))
vpc = vs[0]["VpcId"]
subs = ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]
byname = {tag(s, "Name"): s for s in subs}

want = {"public-a": ("10.20.0.0/24", "us-east-1a"), "public-b": ("10.20.1.0/24", "us-east-1b"),
        "private-a": ("10.20.10.0/24", "us-east-1a"), "private-b": ("10.20.11.0/24", "us-east-1b")}
if len(subs) != 4: fail("the VPC must have exactly 4 subnets, found %d" % len(subs))
for n, (cidr, az) in want.items():
    s = byname.get(n)
    if not s: fail("subnet tagged Name=%s not found" % n)
    if s["CidrBlock"] != cidr or s["AvailabilityZone"] != az: fail("%s must be %s in %s" % (n, cidr, az))
    pub = n.startswith("public")
    if bool(s["MapPublicIpOnLaunch"]) != pub: fail("%s: MapPublicIpOnLaunch must be %s" % (n, pub))
PY
