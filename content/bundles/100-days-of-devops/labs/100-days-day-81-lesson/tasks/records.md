The zone `mf-demo.test` already exists (`aws route53 list-hosted-zones`). Its record `www` still points at the old server with a one-day TTL. Make these changes in the zone:

- `www` (type A): the new address `203.0.113.20` with a TTL of 60 seconds, replacing the old record (there must be exactly one `www` A record afterwards)
- `docs` (type CNAME): an alias name for `www.mf-demo.test`
- the apex `mf-demo.test` (type MX): one mail server, priority 10, host `mail.mf-demo.test`
- the apex `mf-demo.test` (type TXT): the single SPF policy `"v=spf1 -all"` (Route 53 wants TXT values wrapped in double quotes)

There must be no CNAME at the apex.
