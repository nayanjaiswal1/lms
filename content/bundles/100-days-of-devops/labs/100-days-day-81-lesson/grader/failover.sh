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
l = recs("shop.mf-demo.test", "A")
if len(l) != 2: fail("expected exactly two A records for shop.mf-demo.test, found %d" % len(l))
by = {x.get("SetIdentifier"): x for x in l}
if set(by) != {"primary", "secondary"}: fail("the set identifiers must be primary and secondary")
p, s = by["primary"], by["secondary"]
if p.get("Failover") != "PRIMARY" or s.get("Failover") != "SECONDARY": fail("primary needs Failover PRIMARY and secondary needs Failover SECONDARY")
if vals(p) != ["203.0.113.40"] or vals(s) != ["203.0.113.41"]: fail("primary must point at 203.0.113.40 and secondary at 203.0.113.41")
if p.get("TTL") != 60 or s.get("TTL") != 60: fail("both records need TTL 60")
if "Weight" in p or "Weight" in s: fail("failover records must not also be weighted")
if s.get("HealthCheckId"): fail("the secondary should not have a health check")
hid = p.get("HealthCheckId")
if not hid: fail("the primary record needs a health check (HealthCheckId)")
try: h = r53.get_health_check(HealthCheckId=hid)["HealthCheck"]["HealthCheckConfig"]
except Exception: fail("the health check of the primary record does not exist")
if h.get("Type") != "HTTP" or h.get("IPAddress") != "203.0.113.40" or h.get("Port") != 80 or h.get("ResourcePath") != "/healthz":
    fail("the health check must be HTTP to 203.0.113.40 port 80 path /healthz")
PY
