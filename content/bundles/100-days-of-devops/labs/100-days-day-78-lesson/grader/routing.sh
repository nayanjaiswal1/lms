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

igws = ec2.describe_internet_gateways(Filters=[{"Name": "attachment.vpc-id", "Values": [vpc]}])["InternetGateways"]
if len(igws) != 1 or tag(igws[0], "Name") != "mf-igw": fail("exactly one internet gateway tagged Name=mf-igw must be attached to the VPC")
igw = igws[0]["InternetGatewayId"]
rts = ec2.describe_route_tables(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["RouteTables"]
def to_igw(rt): return any(r.get("GatewayId", "").startswith("igw-") and r.get("DestinationCidrBlock") == "0.0.0.0/0" for r in rt["Routes"])
pub = [r for r in rts if tag(r, "Name") == "public-rt"]
if len(pub) != 1: fail("need exactly one route table tagged Name=public-rt")
if not any(r.get("GatewayId") == igw and r.get("DestinationCidrBlock") == "0.0.0.0/0" for r in pub[0]["Routes"]): fail("public-rt needs 0.0.0.0/0 -> mf-igw")
assoc = {a.get("SubnetId") for a in pub[0]["Associations"]}
if assoc != {byname["public-a"]["SubnetId"], byname["public-b"]["SubnetId"]}: fail("public-rt must be associated with public-a and public-b only")
for r in rts:
    if r is not pub[0] and to_igw(r): fail("another route table also routes to an internet gateway")
PY
