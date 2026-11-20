export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
s3 = c("s3")
try: s3.head_bucket(Bucket="mf-assets")
except Exception: fail("bucket mf-assets not found")
if s3.get_bucket_versioning(Bucket="mf-assets").get("Status") != "Enabled": fail("versioning is not Enabled on mf-assets")
vs = [v for v in s3.list_object_versions(Bucket="mf-assets", Prefix="config/app.json").get("Versions", []) if v["Key"] == "config/app.json"]
if len(vs) < 2: fail("config/app.json has %d version(s), need at least 2" % len(vs))
body = lambda v: s3.get_object(Bucket="mf-assets", Key="config/app.json", VersionId=v["VersionId"])["Body"].read()
latest = [v for v in vs if v["IsLatest"]][0]
local = open("/home/labuser/work/day-77/app.json", "rb").read()
if body(latest) != local: fail("the newest version is not the current local app.json")
if not any(body(v) != body(latest) for v in vs): fail("all versions are identical: change the file between uploads")
PY
