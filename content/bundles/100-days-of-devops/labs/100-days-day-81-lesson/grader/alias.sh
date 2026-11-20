export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
r53 = c("route53")
def nm(s): return s.rstrip(".").lower()
zs = [z for z in r53.list_hosted_zones()["HostedZones"] if nm(z["Name"]) == "mf-demo.test"]
if len(zs) != 1: fail("need exactly one hosted zone named mf-demo.test, found %d" % len(zs))
ZID = zs[0]["Id"]
def recs(name, typ):
    out, kw = [], {}
    while True:
        p = r53.list_resource_record_sets(HostedZoneId=ZID, **kw)
        out += p["ResourceRecordSets"]
        if not p.get("IsTruncated"): break
        kw = {"StartRecordName": p["NextRecordName"], "StartRecordType": p["NextRecordType"]}
    return [x for x in out if nm(x["Name"]) == nm(name) and x["Type"] == typ]
def vals(x): return sorted(v["Value"] for v in x.get("ResourceRecords", []))
def one(name, typ):
    l = recs(name, typ)
    if len(l) != 1: fail("expected exactly one %s record for %s, found %d" % (typ, name, len(l)))
    return l[0]
lb = [x for x in c("elbv2").describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "edge-alb"]
if not lb: fail("load balancer edge-alb not found")
lb = lb[0]
a = one("mf-demo.test", "A")
at = a.get("AliasTarget")
if not at: fail("the apex A record must be an alias record (AliasTarget), not a list of addresses")
if "ResourceRecords" in a or "TTL" in a: fail("an alias record has no TTL and no ResourceRecords")
dn = nm(at["DNSName"])
if dn.startswith("dualstack."): dn = dn[len("dualstack."):]
if dn != nm(lb["DNSName"]): fail("the alias must point at the DNS name of edge-alb: %s" % lb["DNSName"])
if at["HostedZoneId"] != lb["CanonicalHostedZoneId"]: fail("the alias HostedZoneId must be the balancer's canonical hosted zone id")
if at["EvaluateTargetHealth"] is not True: fail("EvaluateTargetHealth must be true")
w = one("www.mf-demo.test", "A")
if "AliasTarget" in w or not w.get("ResourceRecords"): fail("www must stay a plain A record")
PY
