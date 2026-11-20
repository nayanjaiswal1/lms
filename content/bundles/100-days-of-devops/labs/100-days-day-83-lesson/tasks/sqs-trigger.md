Orders arrive on a queue and the `live` alias processes them.

- Create the queues `orders-dlq` and `orders-q`. On `orders-q` set the visibility timeout to at least six times the function timeout, and a redrive policy that moves a message to `orders-dlq` after 3 failed receives.
- Give the role `orders-fn-role` a policy that lets it `sqs:ReceiveMessage`, `sqs:DeleteMessage` and `sqs:GetQueueAttributes` on `orders-q` and on nothing else.
- Create an event source mapping from `orders-q` to the alias `orders-fn:live` with batch size 5.
- Reserve concurrency 2 for `orders-fn`, so a flood of orders cannot use up every execution slot of the account.

Note: the mock resolves an alias to its version when it stores the mapping, so the check accepts the alias or the version it currently points to, but never the bare function name.
