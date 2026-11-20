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
w = one("www.mf-demo.test", "A")
if "AliasTarget" in w or w.get("TTL") != 60 or vals(w) != ["203.0.113.20"]:
    fail("www must be an A record with TTL 60 and the single value 203.0.113.20")
d = one("docs.mf-demo.test", "CNAME")
if [nm(v) for v in vals(d)] != ["www.mf-demo.test"]: fail("docs must be a CNAME to www.mf-demo.test")
m = one("mf-demo.test", "MX")
if [" ".join([v.split()[0], nm(v.split()[1])]) for v in vals(m) if len(v.split()) == 2] != ["10 mail.mf-demo.test"] or len(vals(m)) != 1:
    fail("the apex MX record must hold exactly one value: priority 10 and host mail.mf-demo.test")
t = one("mf-demo.test", "TXT")
tv = vals(t)
if len(tv) != 1 or not tv[0].startswith('"') or tv[0].strip('"') != "v=spf1 -all":
    fail('the apex TXT record must be the single quoted value "v=spf1 -all"')
if recs("mf-demo.test", "CNAME"): fail("a CNAME cannot live at the zone apex: it would hide the NS, SOA, MX and TXT records")
PY
