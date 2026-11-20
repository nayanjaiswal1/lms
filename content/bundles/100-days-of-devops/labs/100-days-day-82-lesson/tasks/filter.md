The EU team wants its own queue. Subscribe the existing queue `eu-q` to `order-events` with raw message delivery and a filter policy on the message attributes, so that it receives a message only when both conditions hold:

- the string attribute `region` starts with `eu-`
- the number attribute `amount` is at least 100

The check publishes several messages with different attributes and requires `eu-q` to receive exactly the matching ones.
