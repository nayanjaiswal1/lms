export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
/opt/moto/bin/python - <<'PY'
import boto3, os, sys, json, uuid
EP = os.environ["AWS_ENDPOINT_URL"]
def c(s): return boto3.client(s, endpoint_url=EP)
def fail(m):
    print(m); sys.exit(1)
sqs, sns = c("sqs"), c("sns")
def qarn(n): return "arn:aws:sqs:us-east-1:123456789012:" + n
topics = [t["TopicArn"] for t in sns.list_topics()["Topics"] if t["TopicArn"].endswith(":order-events")]
if not topics: fail("topic order-events not found")
topic = topics[0]
subs = {s["Endpoint"]: s for s in sns.list_subscriptions_by_topic(TopicArn=topic)["Subscriptions"] if s["Protocol"] == "sqs"}
for n in ("billing-q", "shipping-q"):
    s = subs.get(qarn(n))
    if not s: fail("%s is not subscribed to order-events with protocol sqs" % n)
    at = sns.get_subscription_attributes(SubscriptionArn=s["SubscriptionArn"])["Attributes"]
    if at.get("RawMessageDelivery") != "true": fail("raw message delivery is not enabled for %s" % n)
probe = "order-" + uuid.uuid4().hex
sns.publish(TopicArn=topic, Message=probe)
for n in ("billing-q", "shipping-q"):
    u = sqs.get_queue_url(QueueName=n)["QueueUrl"]
    bodies = []
    for i in range(5):
        r = sqs.receive_message(QueueUrl=u, MaxNumberOfMessages=10, WaitTimeSeconds=0).get("Messages", [])
        for m in r:
            bodies.append(m["Body"])
            sqs.delete_message(QueueUrl=u, ReceiptHandle=m["ReceiptHandle"])
        if probe in bodies: break
    if probe not in bodies: fail("%s did not receive the published message as plain text (got %s)" % (n, [b[:40] for b in bodies]))
PY
