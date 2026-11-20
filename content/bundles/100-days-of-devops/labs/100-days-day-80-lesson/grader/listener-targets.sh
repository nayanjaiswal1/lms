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

l = lb(); t = tg("web-tg")
ls = elb.describe_listeners(LoadBalancerArn=l["LoadBalancerArn"])["Listeners"]
http = [x for x in ls if x["Port"] == 80 and x["Protocol"] == "HTTP"]
if len(http) != 1: fail("web-alb needs one HTTP listener on port 80")
acts = http[0]["DefaultActions"]
if len(acts) != 1 or acts[0]["Type"] != "forward" or acts[0].get("TargetGroupArn") != t["TargetGroupArn"]: fail("the default action must forward to web-tg")
want = set()
for r in ec2.describe_instances(Filters=[{"Name": "tag:Role", "Values": ["app"]}, {"Name": "instance-state-name", "Values": ["running"]}])["Reservations"]:
    want |= {i["InstanceId"] for i in r["Instances"]}
got = {d["Target"]["Id"] for d in elb.describe_target_health(TargetGroupArn=t["TargetGroupArn"])["TargetHealthDescriptions"]}
if len(want) != 2 or got != want: fail("web-tg must have exactly the two Role=app instances registered")
PY
