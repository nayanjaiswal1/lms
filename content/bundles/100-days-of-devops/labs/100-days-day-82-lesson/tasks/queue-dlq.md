Create two standard queues: `orders-dlq` and `orders`. Configure `orders` so that:

- a received message stays invisible to other consumers for 60 seconds (visibility timeout)
- a message that has been received 3 times without being deleted is moved to `orders-dlq` (a redrive policy with `maxReceiveCount` 3)

`orders-dlq` itself must have no redrive policy. The check sends a real message through `orders`, receives it without deleting it, and watches where it ends up.
