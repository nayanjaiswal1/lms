export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
s3 = c("s3")
try: rules = s3.get_bucket_lifecycle_configuration(Bucket="mf-assets")["Rules"]
except Exception: fail("no lifecycle configuration on mf-assets")
by = {r["ID"]: r for r in rules}
a = by.get("expire-logs"); b = by.get("trim-old-versions")
if not a or not b: fail("both rules expire-logs and trim-old-versions are required")
pref = lambda r: r.get("Filter", {}).get("Prefix", r.get("Prefix", ""))
if a["Status"] != "Enabled" or pref(a) != "logs/" or a.get("Expiration", {}).get("Days") != 30: fail("expire-logs must be Enabled, prefix logs/, Expiration Days 30")
if b["Status"] != "Enabled" or pref(b) != "" or b.get("NoncurrentVersionExpiration", {}).get("NoncurrentDays") != 14: fail("trim-old-versions must be Enabled, apply to the whole bucket and use NoncurrentDays 14")
if "Expiration" in b and b["Expiration"].get("Days"): fail("trim-old-versions must not expire current objects")
try: json.load(open("/home/labuser/work/day-77/lifecycle.json"))
except Exception: fail("lifecycle.json is missing or invalid")
PY
