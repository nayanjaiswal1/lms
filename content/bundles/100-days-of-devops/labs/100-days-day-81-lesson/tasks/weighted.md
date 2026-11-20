Create a weighted routing split for `api.mf-demo.test` (type A, TTL 60 on both records):

- set identifier `stable`, weight 90, value `203.0.113.30`
- set identifier `canary`, weight 10, value `203.0.113.31`

There must be exactly these two A records for the name `api`, and no other routing policy on them.
