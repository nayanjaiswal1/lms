export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
ec2 = c("ec2"); elb = c("elbv2")
tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
vpc = ec2.describe_vpcs(Filters=[{"Name": "tag:Name", "Values": ["lb-vpc"]}])["Vpcs"][0]["VpcId"]
subs = {tag(s, "Name"): s["SubnetId"] for s in ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]}
sg = ec2.describe_security_groups(Filters=[{"Name": "group-name", "Values": ["lb-sg"]}])["SecurityGroups"][0]["GroupId"]
def lb():
    l = [x for x in elb.describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "web-alb"]
    if not l: fail("load balancer web-alb not found")
    return l[0]
def tg(name):
    t = [x for x in elb.describe_target_groups()["TargetGroups"] if x["TargetGroupName"] == name]
    if not t: fail("target group %s not found" % name)
    return t[0]

l = lb(); a = tg("api-tg"); w = tg("web-tg")
if (a["Protocol"], a["Port"], a["VpcId"]) != ("HTTP", 9090, vpc) or a.get("HealthCheckPath") != "/healthz": fail("api-tg must be HTTP 9090 in lb-vpc with health check /healthz")
ls = [x for x in elb.describe_listeners(LoadBalancerArn=l["LoadBalancerArn"])["Listeners"] if x["Port"] == 80]
if len(ls) != 1: fail("no listener on port 80")
rules = elb.describe_rules(ListenerArn=ls[0]["ListenerArn"])["Rules"]
dflt = [r for r in rules if r["IsDefault"]][0]
if dflt["Actions"][0].get("TargetGroupArn") != w["TargetGroupArn"]: fail("the default action must still forward to web-tg")
named = {r["Priority"]: r for r in rules if not r["IsDefault"]}
if set(named) != {"5", "10"}: fail("expected exactly the rules with priorities 5 and 10, found %s" % sorted(named))
def paths(r): return [v for cnd in r["Conditions"] if cnd["Field"] == "path-pattern" for v in (cnd.get("Values") or cnd.get("PathPatternConfig", {}).get("Values", []))]
r10, r5 = named["10"], named["5"]
if paths(r10) != ["/api/*"] or len(r10["Actions"]) != 1 or r10["Actions"][0]["Type"] != "forward" or r10["Actions"][0].get("TargetGroupArn") != a["TargetGroupArn"]: fail("priority 10 must forward /api/* to api-tg")
fr = r5["Actions"][0].get("FixedResponseConfig", {}) if len(r5["Actions"]) == 1 else {}
if paths(r5) != ["/admin/*"] or r5["Actions"][0]["Type"] != "fixed-response" or fr.get("StatusCode") != "403" or fr.get("ContentType") != "text/plain" or fr.get("MessageBody") != "denied":
    fail("priority 5 must answer /admin/* with fixed-response 403 text/plain denied")
PY
