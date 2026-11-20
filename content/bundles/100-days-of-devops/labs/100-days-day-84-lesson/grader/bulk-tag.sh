export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, csv
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
ec2 = c("ec2"); s3 = c("s3")
ins = [i for r in ec2.describe_instances()["Reservations"] for i in r["Instances"]]
tg = lambda i: {t["Key"]: t["Value"] for t in i.get("Tags", [])}
by = {tg(i).get("Name"): i for i in ins}
byid = {i["InstanceId"]: i for i in ins}
def btags(b):
    try: return {t["Key"]: t["Value"] for t in s3.get_bucket_tagging(Bucket=b)["TagSet"]}
    except Exception: return {}
rows = list(csv.DictReader(open("/home/labuser/work/day-84/.orig/owners.csv")))
if len(rows) != 5: fail("the seeded account is damaged: reset the lab")
for r in rows:
    k = r["resource"]
    if k.startswith("i-"): t = tg(byid[k]) if k in byid else None
    elif k in by: t = tg(by[k])
    else: t = btags(k)
    if t is None: fail("%s no longer exists" % k)
    if t.get("Team") != r["team"] or t.get("CostCenter") != r["cost_center"]:
        fail("%s must have Team=%s and CostCenter=%s, found Team=%s CostCenter=%s" % (k, r["team"], r["cost_center"], t.get("Team"), t.get("CostCenter")))
    bad = [x for x in t if x.lower() in ("team", "costcenter") and x not in ("Team", "CostCenter")]
    if bad: fail("%s still has the wrongly spelled key %s" % (k, ", ".join(bad)))
def has(t, want, who):
    for k, v in want.items():
        if t.get(k) != v: fail("%s lost its tag %s (found %r): tags it already had must be kept" % (who, k, t.get(k)))
has(tg(by["batch-1"]), {"Name": "batch-1", "Env": "dev"}, "batch-1")
has(tg(by["ml-train-1"]), {"Name": "ml-train-1", "Env": "dev"}, "ml-train-1")
has(btags("mf-ml-84"), {"Name": "mf-ml-84"}, "mf-ml-84")
full = {"Env": "prod", "Team": "payments", "CostCenter": "cc-100"}
for n in ("api-1", "web-1"):
    if tg(by[n]) != dict(full, Name=n, Seed="1"): fail("%s already complied and must not be changed" % n)
if btags("mf-data-84") != {"Name": "mf-data-84", "Team": "payments", "CostCenter": "cc-100"}: fail("mf-data-84 already complied and must not be changed")
PY
