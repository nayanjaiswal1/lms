export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
ec2 = c("ec2")
tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
def instances(*flt):
    out = []
    for r in ec2.describe_instances(Filters=list(flt))["Reservations"]:
        out += [i for i in r["Instances"] if i["State"]["Name"] not in ("terminated", "shutting-down")]
    return out

ud = open("/home/labuser/work/day-79/user-data.sh", "rb").read() if os.path.exists("/home/labuser/work/day-79/user-data.sh") else fail("user-data.sh not found")
if not ud.startswith(b"#!/bin/bash") or b"web-1" not in ud or b"/etc/hostname" not in ud: fail("user-data.sh must start with #!/bin/bash and write web-1 to /etc/hostname")
imgs = ec2.describe_images(Filters=[{"Name": "name", "Values": ["ubuntu/images/*"]}])["Images"]
newest = sorted(imgs, key=lambda i: i["Name"])[-1]["ImageId"]
ws = instances({"Name": "tag:Name", "Values": ["web-1"]})
if len(ws) != 1: fail("need exactly one non-terminated instance tagged Name=web-1, found %d" % len(ws))
i = ws[0]
if i["ImageId"] != newest: fail("web-1 must use the newest Ubuntu image (%s), it uses %s" % (newest, i["ImageId"]))
if i["InstanceType"] != "t3.micro": fail("instance type must be t3.micro")
sub = ec2.describe_subnets(SubnetIds=[i["SubnetId"]])["Subnets"][0]
if tag(sub, "Name") != "platform-subnet": fail("web-1 must run in platform-subnet")
if "platform-sg" not in [g["GroupName"] for g in i["SecurityGroups"]]: fail("web-1 must use security group platform-sg")
if tag(i, "Env") != "dev": fail("web-1 needs the tag Env=dev")
import base64
got = base64.b64decode(ec2.describe_instance_attribute(InstanceId=i["InstanceId"], Attribute="userData")["UserData"].get("Value", ""))
if got != ud: fail("the user data stored on the instance is not the content of user-data.sh")
PY
