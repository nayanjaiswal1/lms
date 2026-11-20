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
l = recs("api.mf-demo.test", "A")
if len(l) != 2: fail("expected exactly two A records for api.mf-demo.test, found %d" % len(l))
by = {x.get("SetIdentifier"): x for x in l}
if set(by) != {"stable", "canary"}: fail("the set identifiers must be stable and canary")
for sid, wt, ip in (("stable", 90, "203.0.113.30"), ("canary", 10, "203.0.113.31")):
    x = by[sid]
    if x.get("Weight") != wt: fail("%s must have weight %d, found %s" % (sid, wt, x.get("Weight")))
    if vals(x) != [ip]: fail("%s must point at %s" % (sid, ip))
    if x.get("TTL") != 60: fail("%s must have TTL 60" % sid)
    if "Failover" in x or "Region" in x or "GeoLocation" in x or "AliasTarget" in x: fail("%s must use only the weighted policy" % sid)
PY
