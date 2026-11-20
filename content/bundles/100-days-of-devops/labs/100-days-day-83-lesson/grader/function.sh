export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json, base64, hashlib, zipfile, importlib, random
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
def _l(x): return x if isinstance(x, list) else [x]
iam = c("iam"); lam = c("lambda")
try: role = iam.get_role(RoleName="orders-fn-role")["Role"]
except Exception: fail("role orders-fn-role not found")
sts = _l(role["AssumeRolePolicyDocument"]["Statement"])
if len(sts) != 1 or sts[0].get("Effect") != "Allow" or "sts:AssumeRole" not in _l(sts[0].get("Action")) or _l(sts[0].get("Principal", {}).get("Service", [])) != ["lambda.amazonaws.com"] or set(sts[0].get("Principal", {})) != {"Service"}:
    fail("the trust policy of orders-fn-role must allow only Service lambda.amazonaws.com to sts:AssumeRole")
try: cfg = lam.get_function(FunctionName="orders-fn")["Configuration"]
except Exception: fail("function orders-fn not found")
if cfg["Runtime"] != "python3.12": fail("runtime must be python3.12, found %s" % cfg["Runtime"])
if cfg["Handler"] != "handler.handle": fail("handler must be handler.handle, found %s" % cfg["Handler"])
if cfg["Timeout"] != 15 or cfg["MemorySize"] != 256: fail("timeout must be 15 and memory 256, found %s and %s" % (cfg["Timeout"], cfg["MemorySize"]))
if cfg["Role"] != role["Arn"]: fail("the function must use the role orders-fn-role")
env = cfg.get("Environment", {}).get("Variables", {})
if env.get("QUEUE_NAME") != "orders" or env.get("LOG_LEVEL") != "info": fail("environment must contain QUEUE_NAME=orders and LOG_LEVEL=info, found %s" % env)
Z = "/home/labuser/work/day-83/function.zip"
try: raw = open(Z, "rb").read()
except Exception: fail("function.zip not found in /home/labuser/work/day-83")
if base64.b64encode(hashlib.sha256(raw).digest()).decode() != cfg["CodeSha256"]: fail("the deployed code is not the content of function.zip (upload this zip)")
names = zipfile.ZipFile(Z).namelist()
if "handler.py" not in names: fail("handler.py must be at the root of the zip, found %s" % names)
if zipfile.ZipFile(Z).read("handler.py") != open("/home/labuser/work/day-83/src/handler.py", "rb").read(): fail("handler.py in the zip differs from src/handler.py")
mod, fn = cfg["Handler"].split(".")
sys.path.insert(0, Z)
os.environ["QUEUE_NAME"] = env["QUEUE_NAME"]
try:
    h = getattr(importlib.import_module(mod), fn)
except Exception as e: fail("cannot import %s from the zip: %s" % (cfg["Handler"], e))
amounts = [random.randint(1, 500) for _ in range(random.randint(3, 6))]
ev = {"Records": [{"body": json.dumps({"amount": a})} for a in amounts]}
try: out = h(ev, None)
except Exception as e: fail("the handler raised %r" % e)
if out != {"queue": "orders", "processed": len(amounts), "total": sum(amounts)}: fail("the handler returned %s" % out)
PY
