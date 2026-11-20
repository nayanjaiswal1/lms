export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
lam = c("lambda")
try: latest = lam.get_function(FunctionName="orders-fn")["Configuration"]
except Exception: fail("function orders-fn not found (do task 1 first)")
if latest.get("Environment", {}).get("Variables", {}).get("LOG_LEVEL") != "debug": fail("$LATEST must have LOG_LEVEL=debug")
try: al = lam.get_alias(FunctionName="orders-fn", Name="live")
except Exception: fail("alias live not found on orders-fn")
stable = al["FunctionVersion"]
extra = al.get("RoutingConfig", {}).get("AdditionalVersionWeights", {})
if stable == "$LATEST": fail("an alias that points at $LATEST moves with every code change: point it at a published version")
if len(extra) != 1: fail("alias live needs exactly one additional version with a weight")
cand, w = list(extra.items())[0]
if cand == stable: fail("the candidate must be a different version from the stable one")
if abs(w - 0.1) > 1e-9: fail("the candidate weight must be 0.1, found %s" % w)
def lvl(v):
    return lam.get_function(FunctionName="orders-fn", Qualifier=v)["Configuration"].get("Environment", {}).get("Variables", {}).get("LOG_LEVEL")
if lvl(stable) != "info": fail("the stable version %s must have been published with LOG_LEVEL=info, it has %s" % (stable, lvl(stable)))
if lvl(cand) != "debug": fail("the candidate version %s must have been published with LOG_LEVEL=debug, it has %s" % (cand, lvl(cand)))
PY
