export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json, uuid
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
sqs = c("sqs")
def url(n):
    try: return sqs.get_queue_url(QueueName=n)["QueueUrl"]
    except Exception: fail("queue %s not found" % n)
def attrs(u): return sqs.get_queue_attributes(QueueUrl=u, AttributeNames=["All"])["Attributes"]
q, d = url("orders"), url("orders-dlq")
a, da = attrs(q), attrs(d)
if a.get("VisibilityTimeout") != "60": fail("orders needs a visibility timeout of 60 seconds, found %s" % a.get("VisibilityTimeout"))
if "RedrivePolicy" in da: fail("orders-dlq must not have a redrive policy of its own")
try: rp = json.loads(a["RedrivePolicy"])
except Exception: fail("orders has no redrive policy")
if rp.get("deadLetterTargetArn") != da["QueueArn"]: fail("the redrive policy of orders must point at the ARN of orders-dlq")
if int(rp.get("maxReceiveCount", 0)) != 3: fail("maxReceiveCount must be 3, found %s" % rp.get("maxReceiveCount"))
# Behaviour: a message nobody deletes is received 3 times, then lands in the dead-letter queue.
probe = "probe-" + uuid.uuid4().hex
sqs.send_message(QueueUrl=q, MessageBody=probe)
def got(u, vis=0):
    r = sqs.receive_message(QueueUrl=u, MaxNumberOfMessages=10, VisibilityTimeout=vis, WaitTimeSeconds=0).get("Messages", [])
    return [m for m in r if m["Body"] == probe]
for i in range(3):
    if not got(q): fail("the probe message was not delivered on receive %d" % (i + 1))
got(q)
dead = got(d, 30)
if not dead: fail("after 3 receives the message did not reach orders-dlq")
sqs.delete_message(QueueUrl=d, ReceiptHandle=dead[0]["ReceiptHandle"])
PY
