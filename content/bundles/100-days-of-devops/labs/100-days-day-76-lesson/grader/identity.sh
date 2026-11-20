export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
iam = c("iam")
try:
    iam.get_group(GroupName="ci-runners")
    members = [u["UserName"] for u in iam.get_group(GroupName="ci-runners")["Users"]]
except Exception: fail("group ci-runners not found")
if "ci-bot" not in members: fail("ci-bot is not a member of ci-runners")
keys = [k for k in iam.list_access_keys(UserName="ci-bot")["AccessKeyMetadata"] if k["Status"] == "Active"]
if len(keys) != 1: fail("ci-bot needs exactly one active access key, found %d" % len(keys))
try: kid = open("/home/labuser/work/day-76/ci-bot.keyid").read().strip()
except Exception: fail("ci-bot.keyid not found")
if kid != keys[0]["AccessKeyId"]: fail("ci-bot.keyid does not hold the real access key id")
PY
