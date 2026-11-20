export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
ec2 = c("ec2")
vols = {}
for v in ec2.describe_volumes(Filters=[{"Name": "tag:Seed", "Values": ["1"]}])["Volumes"]:
    vols[next(t["Value"] for t in v["Tags"] if t["Key"] == "Name")] = v
for n in ("scratch-1", "tmp-restore", "old-batch-disk"):
    if n in vols: fail("volume %s is idle and unprotected, it must be deleted" % n)
if "api-1-data" not in vols or vols["api-1-data"]["State"] != "in-use": fail("api-1-data is attached to a running instance and must be kept")
if "ml-checkpoints" not in vols: fail("ml-checkpoints is tagged Keep=true and must not be deleted")
if vols["ml-checkpoints"]["Size"] != 100: fail("ml-checkpoints changed")
snaps = {}
for s in ec2.describe_snapshots(Filters=[{"Name": "tag:Seed", "Values": ["1"]}])["Snapshots"]:
    snaps[next(t["Value"] for t in s["Tags"] if t["Key"] == "Name")] = s
for n in ("db-2024-01", "db-2024-06"):
    if n in snaps: fail("snapshot %s expired before 2026-01-01 and must be deleted" % n)
for n in ("db-2026-09", "legal-hold-2024"):
    if n not in snaps: fail("snapshot %s must be kept (not expired or protected by Keep=true)" % n)
try: got = open("/home/labuser/work/day-84/saved-gb.txt").read().strip()
except Exception: fail("saved-gb.txt not found")
if got != "90": fail("saved-gb.txt holds %r: add up the sizes of the volumes you deleted" % got)
PY
