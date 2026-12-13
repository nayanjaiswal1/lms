---
kind: lesson
stable_key: 100-days/day-83/lesson
course: 100-days-of-devops
section: day-83-serverless
section_title: 'Day 83: Serverless functions'
section_position: 99
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 83: Package a function, ship versions behind an alias, trigger it from a queue'
estimated_minutes: 50
source:
  - original
---

A serverless function is code you hand to the cloud together with a small amount of configuration, and the platform decides where and when it runs. You pay for execution and the platform scales it. Today you build one in the local moto mock: package it, give it an identity, release it in a controlled way, and let a queue drive it. The mock stores everything but never executes a function, so the checks read the stored configuration and run your handler locally from the zip you built. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## The package, the handler and the role

A function has four parts: the **code** (a zip or a container image), the **runtime** that executes it (`python3.12`), the **handler**, and an **execution role**. The handler is a string `file.function`: `handler.handle` means "import `handler.py` from the package root and call `handle(event, context)`". The `event` is a JSON document that depends on the trigger, `context` carries metadata such as the remaining time. Most failures at this stage are packaging errors: the file is one folder too deep in the zip, or the string names the wrong function.

```bash
cd src && python3 -m zipfile -c ../function.zip handler.py   # handler.py at the root
aws lambda create-function --function-name orders-fn --runtime python3.12 \
    --handler handler.handle --role $ROLE_ARN --timeout 15 --memory-size 256 \
    --zip-file fileb://function.zip --environment 'Variables={QUEUE_NAME=orders}'
```

The **execution role** is the identity the function runs as. Its **trust policy** must name the Lambda service as the one allowed to assume it; its permission policies say what the code may do. Configuration such as the queue name travels in **environment variables**, so the same package can run in dev and prod. Memory is the only size knob and it also scales CPU; the timeout is the hard limit per invocation.

[[lab-task:1]]

## Versions and aliases

Every update of the code or configuration changes `$LATEST`. **Publishing** a version copies the current code and configuration into a numbered snapshot that can never change. An **alias** is a named pointer to a version (`live`, `staging`); clients call `orders-fn:live` and a release is just moving the pointer.

```bash
aws lambda publish-version --function-name orders-fn            # prints the new version number
aws lambda create-alias --function-name orders-fn --name live --function-version 3
aws lambda update-alias --function-name orders-fn --name live --function-version 4
```

An alias can also split traffic between two versions with `--routing-config '{"AdditionalVersionWeights":{"4":0.1}}'`: 90 percent of invocations keep going to version 3 and 10 percent test version 4. If error metrics look good you move the alias to 4 and clear the routing; if not, you remove the weight and nothing else needs to change. Never point production at `$LATEST`: it moves under your feet.

[[lab-task:2]]

## Queues, retries, failure and concurrency

A queue is the usual way to decouple a producer from a function. An **event source mapping** is a poller managed by Lambda: it reads messages in batches, invokes the function with the batch as `event["Records"]` and deletes the messages if the function succeeds. If it fails, the messages reappear after the queue's **visibility timeout** and are tried again.

- Set the visibility timeout well above the function timeout (six times is the common rule), or a slow invocation will see its messages delivered a second time.
- Attach a **dead-letter queue** with a `maxReceiveCount`. A message that fails that many times moves there instead of cycling forever, and you can inspect it. Handlers should also be **idempotent**, because delivery is at least once.
- The function role needs `ReceiveMessage`, `DeleteMessage` and `GetQueueAttributes` on that one queue.

**Concurrency** is how many invocations run at the same time. The account has a shared pool. **Reserved concurrency** sets aside a number of slots for one function and also caps it, which protects the function's dependencies from a flood and keeps one noisy function from starving the others.

```bash
aws lambda create-event-source-mapping --function-name orders-fn:live \
    --event-source-arn $QUEUE_ARN --batch-size 5
aws lambda put-function-concurrency --function-name orders-fn --reserved-concurrent-executions 2
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d83-q1", "type": "mcq",
    "prompt": "A queue triggers a function whose timeout is 60 seconds, but the queue's visibility timeout is 30 seconds. What can happen?",
    "options": [
      {"id": "a", "text": "A message still being processed becomes visible again and another invocation processes it, so the work is done twice"},
      {"id": "b", "text": "Lambda raises the visibility timeout to 60 seconds by itself"},
      {"id": "c", "text": "The function is stopped after 30 seconds"},
      {"id": "d", "text": "Nothing: the visibility timeout only matters for dead-letter queues"}
    ],
    "correct": "a",
    "explanation": "The message is hidden only for the visibility timeout. If the function is still running when it ends, the message is delivered again. Keep the queue's timeout comfortably above the function timeout." },
  { "id": "d83-q2", "type": "mcq",
    "prompt": "You want 5 percent of production traffic to try a new build while the rest stays on the old one, and to be able to undo it instantly. What do you use?",
    "options": [
      {"id": "a", "text": "Two published versions behind an alias with a weighted routing configuration; undo by removing the weight"},
      {"id": "b", "text": "Overwrite $LATEST and hope the tests were good enough"},
      {"id": "c", "text": "Create a second function and edit every client to call it"},
      {"id": "d", "text": "Lower the reserved concurrency to 5"}
    ],
    "correct": "a",
    "explanation": "Versions are immutable, the alias is the movable pointer and its routing config splits traffic. Reverting is a change of the alias, not of the callers or the code." }
] }
```
