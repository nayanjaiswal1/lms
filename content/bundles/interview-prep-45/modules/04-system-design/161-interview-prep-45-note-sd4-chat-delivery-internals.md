---
kind: lesson
stable_key: interview-prep-45/note-sd4-chat-delivery-internals
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Chat App Internals, Storage, Presence, Routing and Groups'
position: 161
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day24-design-whatsapp.md
  - learning/interview-prep-60days/day27-rest-day-system-design-review.md
---

"Design a Chat App (WhatsApp)" already covers the main design: the connection gateway tier, per-device durable queues, `server_seq` ordering, the client-generated `msg_id` with an upsert, the Double Ratchet, and fan-out for a 500-person group. "Client-server communication styles" in the Foundations section compares polling, long polling, SSE and WebSockets. This note goes one level lower, to the questions an interviewer asks once the boxes are on the board. How is the message table actually keyed? Where does Kafka fit, and when does it commit? How does presence work without flooding everyone? How does the router reach the right gateway? Why are group receipts counted rather than listed? It also fixes a common oversimplification of how end-to-end encryption sets up keys.

## Put a number on the polling argument

"WebSockets beat polling" is stronger with numbers. With 500 million online users polling every 2 seconds:

```
500,000,000 / 2 s = 250,000,000 requests per second
```

Almost all of those requests return nothing new. A persistent connection replaces them with a heartbeat every 30 seconds or so, plus real messages only when they exist. That is roughly two orders of magnitude fewer requests. Polling also adds up to one polling interval of delay to every message.

## The message pipeline with Kafka

A common production layout puts a durable log between the gateway that receives a message and the code that stores and delivers it:

```
gateway --(publish, key = conversation_id)--> Kafka topic "messages"
                                                  |
             consumer group "persist" ------------+----------- consumer group "deliver"
             writes to the message store                       looks up recipient gateways
                                                               and pushes; offline → push notification
```

- **Use `conversation_id` as the partition key.** All messages in one conversation go to one partition, and Kafka keeps order within a partition. That gives you per-conversation order without any global coordination.
- **Commit the consumer offset only after the work is done** (the row is written, or the push is acknowledged). If a consumer crashes mid-batch, Kafka redelivers from the last committed offset. That is at-least-once delivery, and the existing `msg_id` upsert turns the duplicates into no-ops.
- **Each consumer group reads the stream independently.** Storage, delivery, notifications and spam scoring each get their own consumer group and do not slow each other down. Adding a new consumer later does not touch the write path.
- **One very busy group chat is limited to one partition.** Every message in a hot conversation lands on the same partition, so it is processed one at a time. In practice that is fine, because no single conversation comes close to a partition's throughput.
- **Adding partitions later changes which partition each key maps to.** While the change rolls out, messages for one conversation can briefly sit in two partitions and arrive out of order. Plan the partition count up front, or drain before changing it. The per-conversation `server_seq` lets clients repair a brief reordering.

**Kafka or RabbitMQ?** Kafka suits this pipeline because it handles very high throughput, keeps order per partition, retains messages so a crashed consumer can replay them, and lets several consumer groups read the same data. RabbitMQ is better at per-message routing, priorities and low-latency task queues, but it deletes a message once it is acknowledged, and ordering across competing consumers is not guaranteed.

## Message storage: partition key, clustering key, and bucketing

Chat storage is write-heavy and is almost always read as "the latest N messages in this conversation". A wide-column store such as Cassandra or ScyllaDB fits that pattern. Here is the table:

```sql
CREATE TABLE messages_by_conversation (
    conversation_id uuid,
    bucket          int,        -- e.g. 202612: one partition per conversation per month
    server_seq      bigint,
    message_id      uuid,
    sender_id       uuid,
    ciphertext      blob,
    sent_at         timestamp,
    PRIMARY KEY ((conversation_id, bucket), server_seq)
) WITH CLUSTERING ORDER BY (server_seq DESC);
```

- **The partition key `(conversation_id, bucket)`** decides which nodes store the rows. The **clustering key `server_seq`** sorts rows inside the partition on disk, so "latest 50" is a single sequential read.
- **Why the `bucket`?** Without it, a conversation that has been active for years becomes one huge partition. Very large partitions slow down reads, repairs and compaction. Bucketing by month keeps each partition bounded. Reading older history means stepping back one bucket at a time.
- **Hot and cold tiers.** Recent buckets stay in the wide-column store. Old buckets can be compacted into compressed files in object storage, with a small index of which conversation and bucket lives in which file. Scrolling back years becomes a slower path, and nobody minds. With end-to-end encryption, many products keep only undelivered messages on the server and rely on the devices (plus encrypted backups) for history. That changes the storage estimate entirely, so ask which model the interviewer means.

**A rough storage estimate:** 500 million daily users × 40 messages = 20 billion messages a day. At about 200 bytes each (ciphertext plus metadata), that is 4 TB a day, or about 120 TB for 30 days of hot storage, and about 360 TB once you add three replicas. Media is about 5% of messages at around 200 KB each, roughly 200 TB a day. It goes to object storage, never to the message store.

## Presence without flooding everyone

The online and last-seen indicators look trivial, but they hide a fan-out problem.

**Storing presence** is cheap and short-lived:

```
on connect / every heartbeat (~25 s):  SET presence:{user_id} online EX 60
on clean disconnect:                    DEL presence:{user_id}; SET last_seen:{user_id} <ts>
on crash / network loss:                the key expires by itself after 60 s
```

Never write presence to the primary database. It changes constantly, and losing it does no harm.

**Pushing presence changes** is where the cost is. If every connect and disconnect were sent to all of a user's contacts, a user with 500 contacts who flickers on and off a bad mobile network would cause thousands of pushes a minute. Two standard fixes:

- **Lazy subscription:** send presence updates only to clients that currently have a chat with that user open. Everyone else reads presence when they open the chat.
- **Debounce:** wait a few seconds before announcing "offline", so a brief network drop does not show as offline and then online again.

## Routing a message to the gateway that holds the socket

The main lesson mentions a shared registry. Here are the moving parts:

```
on connect:     SET conn:{device_id} gw-17 EX 90      (refreshed with each heartbeat)
on deliver:     gw = GET conn:{device_id}
                if gw: publish the message on channel "gw:17" (Redis pub/sub or an internal topic)
                else: write to the device's durable queue + send a push notification
```

- **Each gateway subscribes to its own channel** and writes incoming messages to the matching local socket. The router never opens a connection to a specific gateway host.
- **The entry expires if not refreshed.** If a gateway crashes, its entries expire and messages fall back to the durable queue. Delivery still works, it just takes longer.
- **Alternative: consistent hashing of `user_id` to a gateway.** This needs no registry lookup. The catch is that adding or removing a gateway forces some users to reconnect to a different node, and load balancers must route by user rather than by least connections.

## Group delivery receipts are counted, not listed

In a one-to-one chat, each message has one recipient and so one "delivered" and one "read" event. In a 1,000-member group, tracking every member for every message means up to 2,000 receipt events per message, each sent back to the sender.

- Store receipts as **counters per message** (`delivered_count`, `read_count`), plus a per-member "read up to `server_seq` N" marker. One marker per member per group replaces one row per member per message.
- The sender sees "read by 247". The full list of who read it is built on demand from the markers when someone opens the "info" screen.
- Rate-limit how often each member can post per group (a token bucket keyed by `group_id:user_id`). Large groups are an obvious target for spam.

## End-to-end encryption: what the server actually does

A common simplification is "A encrypts the message with B's public key." That is not how the Signal Protocol works, and the real version tells you what the server must store:

1. Each device uploads a **prekey bundle** to the server: a long-term identity public key, a signed prekey, and a batch of one-time prekeys. The server stores only public keys.
2. To start a session while B is offline, A downloads B's bundle and runs a key agreement (X3DH) to derive a shared secret. **The server hands out each one-time prekey only once.**
3. From then on, the **Double Ratchet** derives a new key for every message, as the main lesson describes.

In system design terms, this means a **key directory service** with an "upload prekeys" and a "claim one prekey" API. You need a policy for when a device runs out of one-time prekeys. For groups, each member sends their own **sender key** to the others over the pairwise sessions. When a member leaves, everyone rotates their sender key, so the person who left cannot read future messages.

Media works the same way. The sender encrypts the file with a random symmetric key, uploads the ciphertext to object storage, and puts the object reference plus that key inside the encrypted message. Storage and the CDN only ever see ciphertext.

## Follow-up: "Add message search"

This is a trap. In a normal system, the answer is to add a consumer group that indexes messages into a search engine, without touching the write path. With end-to-end encryption, the server has only ciphertext and cannot index anything. Search has to run on the device, against messages it has already decrypted. Give that answer, and explain why the usual pattern does not apply here.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd4-chat-q1", "type": "mcq",
      "prompt": "A message consumer reads from a Kafka topic partitioned by conversation_id, writes each message to the store, then pushes it to the recipient. When should it commit its offset?",
      "options": [
        {"id":"a","text":"As soon as it reads the message, so a crash never causes a duplicate"},
        {"id":"b","text":"After the store write and push succeed; a crash before that causes a redelivery, which the msg_id upsert turns into a no-op"},
        {"id":"c","text":"Never; Kafka tracks delivery automatically"},
        {"id":"d","text":"Only once per day, to reduce load on the broker"}
      ],
      "correct": "b",
      "explanation": "Committing before the work is done means a crash loses the message: at-most-once delivery. Committing after the work is done gives at-least-once delivery. The duplicates that causes are harmless, because the write is an idempotent upsert keyed on the client-generated msg_id." }
] }
```
