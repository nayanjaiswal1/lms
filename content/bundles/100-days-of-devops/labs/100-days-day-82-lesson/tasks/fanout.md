Create the SNS topic `order-events` and subscribe the existing queues `billing-q` and `shipping-q` to it (protocol `sqs`). Turn on raw message delivery for both subscriptions, so that the queue receives exactly the text that was published and not a JSON envelope around it.

The check publishes a message to the topic and reads it from both queues.
