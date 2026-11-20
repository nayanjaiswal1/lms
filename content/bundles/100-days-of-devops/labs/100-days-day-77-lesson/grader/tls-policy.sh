export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
s3 = c("s3")
try: pol = json.loads(s3.get_bucket_policy(Bucket="mf-assets")["Policy"])
except Exception: fail("mf-assets has no bucket policy")
L = lambda x: x if isinstance(x, list) else [x]
for st in L(pol["Statement"]):
    if st.get("Effect") != "Deny": continue
    pr = st.get("Principal")
    if pr != "*" and pr != {"AWS": "*"}: continue
    if "s3:*" not in L(st.get("Action")): continue
    res = L(st.get("Resource"))
    if "arn:aws:s3:::mf-assets" not in res or "arn:aws:s3:::mf-assets/*" not in res: continue
    cond = st.get("Condition", {}).get("Bool", {})
    if str(cond.get("aws:SecureTransport")).lower() == "false": sys.exit(0)
fail("no Deny statement for Principal *, s3:*, both bucket and object ARNs, with Bool aws:SecureTransport false")
PY
