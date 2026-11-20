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

try: doc = json.load(open("/home/labuser/work/day-76/ci-policy.json"))
except Exception: fail("ci-policy.json is missing or not valid JSON")
try:
    docs = user_docs("ci-bot")
    arn = "arn:aws:iam::123456789012:policy/ci-artifacts"
    stored = managed_docs([arn])[0]
except Exception: fail("ci-bot has no permissions from the managed policy ci-artifacts (create it and attach it to ci-runners)")
if stored != doc: fail("the stored policy ci-artifacts differs from ci-policy.json")
if arn not in [p["PolicyArn"] for p in iam.list_attached_group_policies(GroupName="ci-runners")["AttachedPolicies"]]: fail("ci-artifacts is not attached to ci-runners")
B = "arn:aws:s3:::build-artifacts"
yes = [("s3:GetObject", B + "/app/v1/app.tar"), ("s3:PutObject", B + "/cache/x"), ("s3:ListBucket", B)]
no = [("s3:DeleteObject", B + "/app/v1/app.tar"), ("s3:GetObject", "arn:aws:s3:::other-bucket/x"), ("s3:PutObject", B + "-evil/x"),
      ("s3:ListBucket", "arn:aws:s3:::other-bucket"), ("s3:GetObject", B), ("s3:ListAllMyBuckets", "*"), ("iam:CreateUser", "*"), ("s3:PutBucketPolicy", B)]
for a, r in yes:
    if not can(docs, a, r): fail("ci-bot should be allowed %s on %s" % (a, r))
for a, r in no:
    if can(docs, a, r): fail("ci-bot is allowed %s on %s but should not be" % (a, r))
PY
