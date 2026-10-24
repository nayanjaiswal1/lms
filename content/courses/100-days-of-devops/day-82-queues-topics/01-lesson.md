---
kind: lesson
id_key: 100-days/day-82/lesson
course: 100-days-of-devops
section: day-82-queues-topics
section_title: "Day 82: Queues and topics"
section_position: 98
title: "Day 82: Queues, dead-letter queues and topic fan-out with filters"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-82
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    # The three consumers already exist; the student wires them to a topic.
    for q in billing-q shipping-q eu-q; do aws sqs create-queue --queue-name $q >/dev/null; done
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 82 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
    The queues billing-q, shipping-q and eu-q already exist. Account id: 123456789012, region us-east-1.
    Queue ARN pattern: arn:aws:sqs:us-east-1:123456789012:NAME
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: queue-dlq
    title: Build a work queue with a dead-letter queue
    points: 25
    is_stateful: true
    description: |
      Create two standard queues: `orders-dlq` and `orders`. Configure `orders` so that:

      - a received message stays invisible to other consumers for 60 seconds (visibility timeout)
      - a message that has been received 3 times without being deleted is moved to `orders-dlq` (a redrive policy with `maxReceiveCount` 3)

      `orders-dlq` itself must have no redrive policy. The check sends a real message through `orders`, receives it without deleting it, and watches where it ends up.
    verification_script: |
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
    hint_context: |
      Hint 1: `aws sqs create-queue --queue-name orders-dlq`; create the dead-letter queue first, because the main queue refers to its ARN.
      Hint 2: The ARN is `aws sqs get-queue-attributes --queue-url URL --attribute-names QueueArn --query Attributes.QueueArn --output text`, and the URL comes from `aws sqs get-queue-url --queue-name orders-dlq`.
      Hint 3: Attributes are strings, and RedrivePolicy is a JSON document inside a string, so pass the whole map as JSON: `--attributes '{"VisibilityTimeout":"60","RedrivePolicy":"{\"deadLetterTargetArn\":\"ARN\",\"maxReceiveCount\":\"3\"}"}'` with `aws sqs create-queue --queue-name orders` or `set-queue-attributes`.
    explanation_context: |
      A queue decouples a producer from its consumers: the producer returns as soon as the message is stored, and consumers take work at their own pace. SQS delivers at least once, so a consumer must delete a message after processing it; until then the message is only hidden for the visibility timeout and comes back if the consumer crashed. A message that keeps failing would then loop forever. The redrive policy breaks the loop: after `maxReceiveCount` receives the message moves to a dead-letter queue, where it waits for a human or an alarm instead of blocking the line. The visibility timeout should be longer than the slowest normal processing time, or healthy work is delivered twice. The check proves the behaviour, not only the settings: it receives an unacknowledged message three times and expects to find it in the dead-letter queue.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      aws sqs create-queue --queue-name orders-dlq >/dev/null
      DLQ=$(aws sqs get-queue-attributes --queue-url $(aws sqs get-queue-url --queue-name orders-dlq --query QueueUrl --output text) --attribute-names QueueArn --query Attributes.QueueArn --output text)
      aws sqs create-queue --queue-name orders >/dev/null
      U=$(aws sqs get-queue-url --queue-name orders --query QueueUrl --output text)
      aws sqs set-queue-attributes --queue-url $U --attributes "{\"VisibilityTimeout\":\"60\",\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"$DLQ\\\",\\\"maxReceiveCount\\\":\\\"3\\\"}\"}"
  - id_key: fanout
    title: Fan one topic out to two queues
    points: 25
    is_stateful: true
    description: |
      Create the SNS topic `order-events` and subscribe the existing queues `billing-q` and `shipping-q` to it (protocol `sqs`). Turn on raw message delivery for both subscriptions, so that the queue receives exactly the text that was published and not a JSON envelope around it.

      The check publishes a message to the topic and reads it from both queues.
    verification_script: |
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
    hint_context: |
      Hint 1: `aws sns create-topic --name order-events` prints the topic ARN. A queue ARN looks like `arn:aws:sqs:us-east-1:123456789012:billing-q`.
      Hint 2: `aws sns subscribe --topic-arn TOPIC --protocol sqs --notification-endpoint QUEUE_ARN` returns a SubscriptionArn.
      Hint 3: Raw delivery is a subscription attribute: `aws sns set-subscription-attributes --subscription-arn SUB --attribute-name RawMessageDelivery --attribute-value true`. Do this for both subscriptions.
    explanation_context: |
      A queue has one consumer group; a topic has many subscribers. Publishing to a topic copies the message to every subscription, which is fan-out: billing and shipping each get their own copy and their own pace, and adding a third consumer later needs no change in the publisher. By default SNS wraps the payload in a JSON envelope (message id, topic, timestamp, signature); raw delivery removes it so the consumer sees the original body. In a real account the queue also needs an access policy that lets the topic send to it; the mock does not enforce that, but the production setup always requires it.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      T=$(aws sns create-topic --name order-events --query TopicArn --output text)
      for n in billing-q shipping-q; do
        S=$(aws sns subscribe --topic-arn $T --protocol sqs --notification-endpoint arn:aws:sqs:us-east-1:123456789012:$n --query SubscriptionArn --output text)
        aws sns set-subscription-attributes --subscription-arn $S --attribute-name RawMessageDelivery --attribute-value true
      done
  - id_key: filter
    title: Deliver only matching messages with a filter policy
    points: 25
    is_stateful: true
    description: |
      The EU team wants its own queue. Subscribe the existing queue `eu-q` to `order-events` with raw message delivery and a filter policy on the message attributes, so that it receives a message only when both conditions hold:

      - the string attribute `region` starts with `eu-`
      - the number attribute `amount` is at least 100

      The check publishes several messages with different attributes and requires `eu-q` to receive exactly the matching ones.
    verification_script: |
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
    hint_context: |
      Hint 1: Subscribe `eu-q` the same way as the other queues and set `RawMessageDelivery` to true. The filter is another subscription attribute, `FilterPolicy`, holding a JSON document as a string.
      Hint 2: A filter policy maps attribute names to lists of conditions. A condition can be a plain value, `{"prefix": "eu-"}` or `{"numeric": [">=", 100]}`. All attributes named in the policy must match (AND); the values in one list are alternatives (OR).
      Hint 3: `aws sns set-subscription-attributes --subscription-arn SUB --attribute-name FilterPolicy --attribute-value '{"region":[{"prefix":"eu-"}],"amount":[{"numeric":[">=",100]}]}'`. A message without the attribute does not match.
    explanation_context: |
      Without a filter every subscriber receives every message and has to throw most of them away. A filter policy moves that decision to the topic: SNS evaluates it per subscription and delivers only the matches, so a consumer pays for and processes only what it cares about. Different attributes combine with AND, the values inside one attribute's list combine with OR, and a message that lacks a named attribute does not match. The check includes edge cases on purpose: `europe-x` shares the letters `eu` but not the `eu-` prefix, an amount of exactly 100 is included by `>=`, 99 is not, and messages missing one of the attributes must be dropped. An exact list of regions would pass the happy path and fail on `eu-north-1`.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      T=$(aws sns create-topic --name order-events --query TopicArn --output text)
      S=$(aws sns subscribe --topic-arn $T --protocol sqs --notification-endpoint arn:aws:sqs:us-east-1:123456789012:eu-q --query SubscriptionArn --output text)
      aws sns set-subscription-attributes --subscription-arn $S --attribute-name RawMessageDelivery --attribute-value true
      aws sns set-subscription-attributes --subscription-arn $S --attribute-name FilterPolicy --attribute-value '{"region":[{"prefix":"eu-"}],"amount":[{"numeric":[">=",100]}]}'
---

Two services that call each other directly fail together: when the receiver is slow, down or being deployed, the caller waits or loses the request. A message queue puts a durable buffer between them. Today you build the three patterns almost every event-driven system uses: a work queue with a dead-letter queue, a topic that fans one event out to several consumers, and a filter that sends each consumer only what it needs. Everything runs in the local moto mock; if a command cannot connect, start it with `moto_server -H 127.0.0.1 -p 5566 &`.

## Queues, visibility and dead letters

SQS offers standard queues: nearly unlimited throughput, **at-least-once** delivery (a message can arrive twice) and best-effort ordering. A consumer calls `receive-message`, processes the message and then calls `delete-message`. Between receive and delete the message is hidden from other consumers for the **visibility timeout**; if the consumer crashes and never deletes it, the message reappears and another consumer retries it. Set the timeout longer than the slowest healthy run of the job, otherwise good work is delivered twice.

A **poison message** is one that always fails, for example because its payload is malformed. Left alone it is received, fails and reappears forever. A **dead-letter queue** (DLQ) is an ordinary queue that receives such messages after `maxReceiveCount` attempts, and the **redrive policy** on the source queue names it:

```bash
aws sqs create-queue --queue-name orders-dlq
aws sqs create-queue --queue-name orders --attributes \
  '{"VisibilityTimeout":"60","RedrivePolicy":"{\"deadLetterTargetArn\":\"ARN\",\"maxReceiveCount\":\"3\"}"}'
aws sqs receive-message --queue-url URL --max-number-of-messages 5
```

Queue attributes are always strings, and the redrive policy is JSON inside a JSON string, which is why the quoting looks painful: build it in a file or a variable if the one-liner gets confusing. Put an alarm on the DLQ depth; a non-empty DLQ means something is broken and needs a person.

[[lab-task:1]]

## Topics and fan-out

A queue hands each message to one consumer. A **topic** (SNS) hands each message to every subscriber. The publisher sends one `publish` and does not know who listens; each subscription (an SQS queue, a Lambda function, an HTTP endpoint, an email address) gets its own copy. Putting a queue behind each subscriber gives every consumer its own buffer, its own retry behaviour and its own dead-letter queue, so a slow billing service never holds up shipping.

```bash
TOPIC=$(aws sns create-topic --name order-events --query TopicArn --output text)
SUB=$(aws sns subscribe --topic-arn $TOPIC --protocol sqs \
        --notification-endpoint arn:aws:sqs:us-east-1:123456789012:billing-q --query SubscriptionArn --output text)
aws sns set-subscription-attributes --subscription-arn $SUB --attribute-name RawMessageDelivery --attribute-value true
aws sns publish --topic-arn $TOPIC --message '{"order":17}'
```

By default SNS wraps the text in a JSON envelope with a message id, the topic ARN and a signature. **Raw message delivery** hands the consumer the original body instead, which is what most consumers want. On a real account the queue must also carry an access policy that lets the topic send messages to it, and encryption keys must allow it too. The mock skips that check, so remember it when you move to a real cloud.

[[lab-task:2]]

## Filter policies

When one topic carries every order event, a consumer that only cares about a few of them would receive and discard the rest. A **filter policy** is stored on the subscription and evaluated by SNS: only matching messages are delivered. The policy is a JSON object whose keys are message attribute names and whose values are lists of conditions.

```json
{ "region": [{"prefix": "eu-"}], "amount": [{"numeric": [">=", 100]}] }
```

Rules to remember: different attributes must all match (AND); the entries inside one list are alternatives (OR); a message that lacks an attribute named in the policy does not match; strings can match exactly, by `prefix`, `anything-but` or `exists`; numbers use `numeric` comparisons. Filtering applies to message **attributes** (set on `publish` with `--message-attributes`) unless the subscription is switched to filter on the body. Publishers must therefore set attributes consistently: a typo in the attribute name means silent non-delivery, so test a filter with matching and non-matching messages, as the check does.

```bash
aws sns publish --topic-arn $TOPIC --message order-18 --message-attributes \
  '{"region":{"DataType":"String","StringValue":"eu-west-1"},"amount":{"DataType":"Number","StringValue":"120"}}'
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d82-q1", "type": "mcq",
    "prompt": "A consumer takes a message from a standard queue, starts a job that needs 90 seconds, and the queue's visibility timeout is 30 seconds. What happens?",
    "options": [
      {"id": "a", "text": "After 30 seconds the message becomes visible again, so a second consumer can receive and process it too; set the timeout above the job time or extend it while working"},
      {"id": "b", "text": "The queue waits until the consumer deletes the message, however long that takes"},
      {"id": "c", "text": "The message is moved to the dead-letter queue at once"},
      {"id": "d", "text": "The message is deleted automatically after 30 seconds"}
    ],
    "correct": "a",
    "explanation": "Visibility is a lease, not a lock. When it expires the message returns to the queue, which is the retry mechanism for crashed consumers and the cause of duplicate processing for slow ones." },
  { "id": "d82-q2", "type": "mcq",
    "prompt": "A subscription has the filter policy {\"type\": [\"refund\", \"cancel\"], \"region\": [\"eu\"]}. Which message is delivered?",
    "options": [
      {"id": "a", "text": "Attributes type=cancel and region=eu"},
      {"id": "b", "text": "Attributes type=cancel and region=us"},
      {"id": "c", "text": "Attributes type=sale and region=eu"},
      {"id": "d", "text": "A message with only type=refund and no region attribute"}
    ],
    "correct": "a",
    "explanation": "Values inside one list are alternatives (OR), but every attribute named in the policy must match (AND), and a missing attribute counts as no match." }
] }
```
