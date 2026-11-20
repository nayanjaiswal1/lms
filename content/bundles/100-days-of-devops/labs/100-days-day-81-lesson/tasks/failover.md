Build an active-passive pair for `shop.mf-demo.test` (type A, TTL 60 on both):

- set identifier `primary`, failover role PRIMARY, value `203.0.113.40`, tied to a health check you create: type HTTP, address `203.0.113.40`, port 80, path `/healthz`
- set identifier `secondary`, failover role SECONDARY, value `203.0.113.41`, no health check

Route 53 answers with the primary while its health check passes, and with the secondary when it fails.
