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

sgs = {g["GroupName"]: g for g in ec2.describe_security_groups(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["SecurityGroups"]}
w = sgs.get("web-sg"); d = sgs.get("db-sg")
if not w or not d: fail("web-sg and db-sg must both exist in mf-vpc")
def rules(g):
    out = set()
    for p in g["IpPermissions"]:
        proto = p.get("IpProtocol")
        for r in p.get("IpRanges", []): out.add((proto, p.get("FromPort"), p.get("ToPort"), "cidr", r["CidrIp"]))
        for u in p.get("UserIdGroupPairs", []): out.add((proto, p.get("FromPort"), p.get("ToPort"), "sg", u["GroupId"]))
    return out
if rules(w) != {("tcp", 80, 80, "cidr", "0.0.0.0/0"), ("tcp", 443, 443, "cidr", "0.0.0.0/0"), ("tcp", 22, 22, "cidr", "10.20.0.0/16")}:
    fail("web-sg inbound rules are wrong: %s" % sorted(rules(w)))
if rules(d) != {("tcp", 5432, 5432, "sg", w["GroupId"])}:
    fail("db-sg must allow only tcp 5432 from web-sg, found: %s" % sorted(rules(d)))
PY
