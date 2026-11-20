export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
import re
def _m(p, s, ci=False):
    rx = re.escape(p).replace(r"\*", ".*").replace(r"\?", ".")
    return re.fullmatch(rx, s, re.I if ci else 0) is not None
def _l(x): return x if isinstance(x, list) else [x]
def can(docs, action, res):
    allow = False
    for doc in docs:
        for st in _l(doc["Statement"]):
            if "Condition" in st or any(k.startswith("Not") for k in st): continue
            if not any(_m(a, action, True) for a in _l(st.get("Action", []))): continue
            if not any(_m(r, res) for r in _l(st.get("Resource", []))): continue
            if st["Effect"] == "Deny": return False
            allow = True
    return allow
iam = c("iam")
def managed_docs(arns):
    out = []
    for a in arns:
        v = iam.get_policy(PolicyArn=a)["Policy"]["DefaultVersionId"]
        out.append(iam.get_policy_version(PolicyArn=a, VersionId=v)["PolicyVersion"]["Document"])
    return out
def user_docs(u):
    arns = [p["PolicyArn"] for p in iam.list_attached_user_policies(UserName=u)["AttachedPolicies"]]
    docs = [iam.get_user_policy(UserName=u, PolicyName=n)["PolicyDocument"] for n in iam.list_user_policies(UserName=u)["PolicyNames"]]
    for g in iam.list_groups_for_user(UserName=u)["Groups"]:
        gn = g["GroupName"]
        arns += [p["PolicyArn"] for p in iam.list_attached_group_policies(GroupName=gn)["AttachedPolicies"]]
        docs += [iam.get_group_policy(GroupName=gn, PolicyName=n)["PolicyDocument"] for n in iam.list_group_policies(GroupName=gn)["PolicyNames"]]
    return docs + managed_docs(arns)
def role_docs(r):
    arns = [p["PolicyArn"] for p in iam.list_attached_role_policies(RoleName=r)["AttachedPolicies"]]
    docs = [iam.get_role_policy(RoleName=r, PolicyName=n)["PolicyDocument"] for n in iam.list_role_policies(RoleName=r)["PolicyNames"]]
    return docs + managed_docs(arns)

try: r = iam.get_role(RoleName="app-role")["Role"]
except Exception: fail("role app-role not found")
tp = r["AssumeRolePolicyDocument"]
sts = _l(tp["Statement"])
if len(sts) != 1: fail("the trust policy needs exactly one statement")
st = sts[0]
pr = st.get("Principal")
if st.get("Effect") != "Allow" or "sts:AssumeRole" not in _l(st.get("Action")) or pr != {"Service": "ec2.amazonaws.com"} and pr != {"Service": ["ec2.amazonaws.com"]}:
    fail("the trust policy must allow only Service ec2.amazonaws.com to sts:AssumeRole")
docs = role_docs("app-role")
if not any(s["Effect"] == "Deny" for d in docs for s in _l(d["Statement"])): fail("no explicit Deny statement found")
D = "arn:aws:s3:::data-lake/"
for a, res in [("s3:GetObject", D + "reports/q1.csv"), ("s3:GetObject", D + "archive/2020/a.csv"), ("s3:GetObject", D + "privateer.txt")]:
    if not can(docs, a, res): fail("app-role should be allowed %s on %s" % (a, res))
for a, res in [("s3:GetObject", D + "private/pii.csv"), ("s3:GetObject", D + "private/a/b/c"), ("s3:PutObject", D + "reports/q1.csv"),
               ("s3:GetObject", "arn:aws:s3:::other/x"), ("s3:DeleteObject", D + "reports/q1.csv")]:
    if can(docs, a, res): fail("app-role must not be allowed %s on %s" % (a, res))
PY
