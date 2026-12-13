---
kind: lesson
stable_key: 100-days/day-81/lesson
course: 100-days-of-devops
section: day-81-dns
section_title: 'Day 81: DNS'
section_position: 97
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 81: Hosted zones, record types, alias records and routing policies'
estimated_minutes: 50
source:
  - original
---

Every request starts with a name lookup. DNS turns `www.example.com` into an address, and who answers, how long the answer may be cached and which of several answers you get are all things you configure. Today you work with Route 53 in the local moto mock, so nothing touches a real domain. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`; its state lives in memory only.

## Zones, records and TTL

A **hosted zone** holds the records for one domain. The zone `mf-demo.test` was created for you, with its automatic `NS` and `SOA` records. Every other record has a **name**, a **type**, a **TTL** and one or more values. The types you meet daily: `A` (name to IPv4 address), `AAAA` (IPv6), `CNAME` (name to another name), `MX` (mail servers, with a priority), `TXT` (free text: SPF, domain ownership proofs) and `NS` (who is authoritative).

```bash
ZONE=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
aws route53 list-resource-record-sets --hosted-zone-id $ZONE
aws route53 change-resource-record-sets --hosted-zone-id $ZONE --change-batch file://changes.json
```

Records change through **change batches**: a list of `CREATE`, `DELETE` or `UPSERT` actions applied together. `UPSERT` means "make it so": it creates the record or replaces the one with the same name and type, which makes scripts safe to repeat.

The **TTL** (time to live) tells resolvers how many seconds they may reuse an answer. A long TTL is cheap and fast, a short TTL lets changes show up quickly. Before moving a service to a new address, lower the TTL first and wait out the old one; after the move, raise it again. A **CNAME** makes one name an alias for another, and must be the only record at its name, so it can never sit at the zone apex (the bare `mf-demo.test`) next to the mandatory `NS` and `SOA` records.

[[lab-task:1]]

## Alias records

The apex often has to point at a load balancer or a CDN, and those only give you a DNS name, never a fixed address. A CNAME is not allowed there. Route 53's answer is the **alias record**: it is typed `A` (or `AAAA`) but instead of values it names an AWS resource, and Route 53 resolves it to the resource's current addresses itself.

```bash
aws elbv2 describe-load-balancers --names edge-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text
# AliasTarget: {"HostedZoneId": <the balancer's zone>, "DNSName": <the balancer's name>, "EvaluateTargetHealth": true}
```

Alias records have no TTL of their own, cost nothing per query for AWS targets, and can be used at the apex. `HostedZoneId` inside the alias is the zone where the target lives, not your zone. With `EvaluateTargetHealth` Route 53 stops returning a target the service reports as unhealthy.

[[lab-task:2]]

## Weighted routing

By default a name has one answer. A **routing policy** lets several records share a name and type, told apart by a `SetIdentifier`. Weighted, latency, geolocation and failover are variants of the same idea.

**Weighted** routing hands out answers in proportion to the weights, which makes canary releases and gradual migrations a configuration change: start the new version at weight 1, raise it in steps, and set it to 0 for a rollback. The weights are relative shares, so 90 and 10 behave like 9 and 1.

```bash
# two records, same name and type, different SetIdentifier and Weight
aws route53 list-resource-record-sets --hosted-zone-id $ZONE --query "ResourceRecordSets[?Name=='api.mf-demo.test.']"
```

Keep the TTL low on any record that has a routing policy: resolvers cache their own pick for the TTL, so it sets how fast a weight change reaches users.

[[lab-task:3]]

## Failover and health checks

**Failover** routing is active-passive: queries get the primary record while its **health check** passes, and the secondary when it fails. A health check is made by Route 53 itself against an address, a port and (for HTTP) a path; point it at a cheap `/healthz`, not the home page. The primary record names its check through `HealthCheckId`.

```bash
aws route53 create-health-check --caller-reference shop-1 \
  --health-check-config '{"Type":"HTTP","IPAddress":"203.0.113.40","Port":80,"ResourcePath":"/healthz"}'
```

The user-visible delay after a failure is about the detection time of the health check plus the record's TTL, so the TTL belongs in the design.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d81-q1", "type": "mcq",
    "prompt": "A team must make the bare domain example.com point at a load balancer that only has a DNS name. Which record do they use, and why?",
    "options": [
      {"id": "a", "text": "An alias A record, because a CNAME is not allowed at the zone apex"},
      {"id": "b", "text": "A CNAME record, because it always works for any name"},
      {"id": "c", "text": "A TXT record containing the balancer's name"},
      {"id": "d", "text": "An MX record with priority 0"}
    ],
    "correct": "a",
    "explanation": "A CNAME must be the only record at its name, and the apex always carries NS and SOA records. An alias is resolved by the provider to the target's addresses and is allowed at the apex." },
  { "id": "d81-q2", "type": "mcq",
    "prompt": "A website moves to a new server tonight. Its A record has a TTL of 86400. What is the best preparation?",
    "options": [
      {"id": "a", "text": "Lower the TTL (for example to 60) at least a day before the move, then change the address, then raise the TTL again"},
      {"id": "b", "text": "Change the address now and flush the DNS server"},
      {"id": "c", "text": "Raise the TTL so that resolvers ask less often"},
      {"id": "d", "text": "Delete the record and recreate it after the move"}
    ],
    "correct": "a",
    "explanation": "Resolvers keep the old answer for up to the TTL, and you cannot flush other people's caches. Lowering the TTL beforehand makes the old answer expire quickly when the address changes." },
  { "id": "d81-q3", "type": "mcq",
    "prompt": "You want a new version of a service to receive about 5 percent of lookups, with an instant way back. Which setup fits?",
    "options": [
      {"id": "a", "text": "Two weighted records of the same name, weights 95 and 5, and set the new one's weight to 0 to roll back"},
      {"id": "b", "text": "Two failover records, the new one as the secondary"},
      {"id": "c", "text": "One CNAME that you edit by hand every hour"},
      {"id": "d", "text": "Two A records with different TTLs"}
    ],
    "correct": "a",
    "explanation": "Weights are relative shares of the answers. A failover secondary is used only when the primary is unhealthy, and TTLs do not split traffic." }
] }
```
