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

t = tg("web-tg")
if (t["Protocol"], t["Port"], t["TargetType"], t["VpcId"]) != ("HTTP", 8080, "instance", vpc): fail("web-tg must be HTTP 8080 type instance in lb-vpc")
if t.get("HealthCheckPath") != "/healthz" or t.get("Matcher", {}).get("HttpCode") != "200": fail("web-tg health check must be /healthz expecting 200")
l = lb()
if l["Type"] != "application" or l["Scheme"] != "internet-facing": fail("web-alb must be an internet-facing application load balancer")
if {z["SubnetId"] for z in l["AvailabilityZones"]} != {subs["lb-a"], subs["lb-b"]}: fail("web-alb must span lb-a and lb-b")
if l.get("SecurityGroups") != [sg]: fail("web-alb must use the security group lb-sg")
PY
