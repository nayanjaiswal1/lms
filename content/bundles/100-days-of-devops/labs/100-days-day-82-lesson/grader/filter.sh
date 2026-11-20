export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json, uuid
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
sqs, sns = c("sqs"), c("sns")
topics = [t["TopicArn"] for t in sns.list_topics()["Topics"] if t["TopicArn"].endswith(":order-events")]
if not topics: fail("topic order-events not found")
topic = topics[0]
eu = "arn:aws:sqs:us-east-1:123456789012:eu-q"
subs = [s for s in sns.list_subscriptions_by_topic(TopicArn=topic)["Subscriptions"] if s["Protocol"] == "sqs" and s["Endpoint"] == eu]
if not subs: fail("eu-q is not subscribed to order-events with protocol sqs")
at = sns.get_subscription_attributes(SubscriptionArn=subs[0]["SubscriptionArn"])["Attributes"]
if at.get("RawMessageDelivery") != "true": fail("raw message delivery is not enabled for eu-q")
if not at.get("FilterPolicy"): fail("the eu-q subscription has no filter policy")
tag = uuid.uuid4().hex[:8]
cases = {  # name: (region, amount, expected)
    "A": ("eu-north-1", "250", True), "B": ("eu-west-1", "100", True),
    "C": ("eu-central-1", "99", False), "D": ("us-east-1", "500", False),
    "E": ("europe-x", "500", False), "F": (None, None, False), "G": ("eu-west-1", None, False)}
for k, (reg, amt, _) in cases.items():
    ma = {}
    if reg is not None: ma["region"] = {"DataType": "String", "StringValue": reg}
    if amt is not None: ma["amount"] = {"DataType": "Number", "StringValue": amt}
    sns.publish(TopicArn=topic, Message="%s-%s" % (tag, k), MessageAttributes=ma)
u = sqs.get_queue_url(QueueName="eu-q")["QueueUrl"]
seen = set()
for i in range(5):
    for m in sqs.receive_message(QueueUrl=u, MaxNumberOfMessages=10, WaitTimeSeconds=0).get("Messages", []):
        if m["Body"].startswith(tag + "-"): seen.add(m["Body"][len(tag) + 1:])
        sqs.delete_message(QueueUrl=u, ReceiptHandle=m["ReceiptHandle"])
want = {k for k, v in cases.items() if v[2]}
if seen != want:
    fail("eu-q received %s but should receive exactly %s (region starts with eu- AND amount >= 100)" % (sorted(seen), sorted(want)))
PY
