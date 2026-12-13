---
kind: lesson
stable_key: 100-days/day-82/lesson
course: 100-days-of-devops
section: day-82-queues-topics
section_title: 'Day 82: Queues and topics'
section_position: 98
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 82: Queues, dead-letter queues and topic fan-out with filters'
estimated_minutes: 50
source:
  - original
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
