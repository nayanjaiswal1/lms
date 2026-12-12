---
kind: lesson
stable_key: interview-prep-45/note-sd1-scaling-ladder-lb-details
course: interview-prep-45
section: hld-foundations
section_title: Foundations
section_position: 3
section_group: System Design
title: 'Notes: The Scaling Ladder and Load Balancer Details'
position: 101
estimated_minutes: 20
source:
  - knowledge/System Design/Teaching/Day 01 - Scalability Foundation.md
  - knowledge/System Design/Load Balancer.md
---

"Load Balancing, Proxies, and Scaling Out" covers vertical vs horizontal scaling, statelessness, L4 vs L7, the balancing algorithms, health checks, and failing over the balancer. "Back-of-the-Envelope Estimation" covers the numbers. This note adds two things those lessons leave implicit: the **order** in which to apply scaling fixes when a system slows down, and the load balancer details interviewers probe after the basics, namely TLS handling modes, how an active-passive pair actually fails over, health-check thresholds, where each kind of balancer sits, Kubernetes balancing, and how to structure a "design a load balancer" answer.

## Scalability is not performance

| | Question it answers | Example |
|---|---|---|
| Performance | How fast is one request? | One API call takes 50 ms |
| Scalability | What happens when load grows 100x? | Still 50 ms at 100x, or it collapses |

A fast system can still be unscalable, and a scalable system can still be slow per request. Load grows along several axes at once: requests per second, data size, geographic spread of users, and the number of teams and features touching the system.

## The scaling ladder: climb one rung at a time

When a system slows down, apply fixes in this order. Each rung is cheaper and less risky than the one above it.

1. **Measure and find the bottleneck.** CPU, memory, disk, database connections, slow-query logs, p95 and p99 latency. Never guess.
2. **Optimize what you have.** Add missing indexes, fix N+1 queries, paginate, use connection pooling. Many "scale problems" end here.
3. **Cache.** Move repeated reads to Redis or a CDN.
4. **Scale up.** A bigger machine is the cheapest fix in engineering time.
5. **Scale out the app tier.** Stateless servers behind a load balancer.
6. **Add read replicas.** The primary takes writes, replicas take reads. The catch: replication is usually asynchronous, so replica reads can be slightly stale.
7. **Add queues.** Move slow, non-urgent work (email, thumbnails, analytics) to background workers so users don't wait and spikes are absorbed.
8. **Shard the database.** Last resort: cross-shard joins and transactions become hard, and the shard key is very hard to change later.

Most systems never need rung 8. As a sense check: 1 million requests a day is about 12 per second on average. A single server, a primary database with a replica, and a cache carry that easily.

**Common mistakes that the ladder prevents:**

- Scaling before measuring.
- Splitting into microservices to fix what is really a slow query.
- Storing sessions or uploaded files on an app server's memory or disk.
- Sharding too early.
- Watching only average latency. Users feel the slow tail, so track p95 and p99.
- Calling other services with no timeout, so one slow dependency freezes every worker thread.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd1-ladder-q1", "type": "mcq",
      "prompt": "An API's p99 latency doubled after traffic grew 3x. The team proposes sharding the database. What should come first?",
      "options": [
        {"id":"a","text":"Shard by user id immediately, since growth will continue"},
        {"id":"b","text":"Measure to find the actual bottleneck, then try query fixes and indexes, caching, a bigger machine, and read replicas before sharding"},
        {"id":"c","text":"Rewrite the service as microservices"},
        {"id":"d","text":"Add more app servers without looking at the database"}
      ],
      "correct": "b",
      "explanation": "Sharding is the most expensive and least reversible rung. A 3x traffic increase is usually handled by finding the real bottleneck and applying the cheaper rungs first." }
] }
```

## Where load balancers sit

| Kind | Examples | Notes |
|---|---|---|
| DNS round robin | Several A records for one name | Coarse, no health awareness, and clients cache answers, so a dead IP keeps getting traffic until the TTL expires |
| Hardware appliance | F5, Citrix | Expensive, mostly legacy and enterprise data centers |
| Software | Nginx, HAProxy, Envoy | Cheap, flexible, the default in modern stacks |
| Cloud managed | AWS ALB (L7) and NLB (L4), GCP load balancing | Highly available by default and integrated with autoscaling |

A typical multi-region layout stacks them:

```text
Client -> DNS -> Global LB (geo or latency routing, anycast)
              -> Regional L7 LB (path and header routing, TLS)
              -> Internal L4 LB or service-mesh sidecar
              -> Server pool
```

**Global server load balancing (GSLB)** is the top layer: DNS-based geo or latency routing (for example Route 53 latency or geolocation policies), anycast addresses announced from several sites so BGP routes users to the nearest one, and health-checked failover between regions.

## TLS handling: three modes

| Mode | What happens | Use when |
|---|---|---|
| **Termination** | The balancer decrypts and forwards plain HTTP to the backends | Default inside a trusted network. Saves backend CPU and lets the balancer route on content. Internal traffic is unencrypted. |
| **Passthrough** | The balancer forwards encrypted bytes untouched; backends decrypt | End-to-end encryption is required and an L4 balancer is enough. The balancer cannot route on path or headers because it cannot see them. |
| **Re-encryption** | The balancer decrypts, inspects, then opens a new TLS connection to the backend | Compliance requires encryption on every hop, but you still want L7 routing. Costs two handshakes' worth of CPU. |

## Health-check thresholds and active-passive failover

A health check has four knobs: **interval**, **timeout**, an **unhealthy threshold** (fail N checks in a row before removal), and a **healthy threshold** (pass M checks in a row before readmission). Requiring several consecutive results in each direction prevents **flapping**, where a borderline server is added and removed every few seconds.

An **active-passive** balancer pair shares one **virtual IP**. The active node owns it and sends heartbeats using VRRP (commonly via keepalived). When the heartbeats stop, the passive node claims the virtual IP and starts answering. Clients keep using the same address. **Active-active** instead runs several balancers at once behind DNS or an anycast address and splits traffic between them.

## Kubernetes load balancing

- A **Service** of type `ClusterIP` gives pods one stable internal address. **kube-proxy** load-balances at L4 across the Service's pod endpoints. In `iptables` mode, rule matching grows linearly with the number of rules; `IPVS` mode uses kernel hash tables, so lookups stay fast with thousands of Services.
- `NodePort` exposes the Service on a port of every node. `LoadBalancer` asks the cloud provider to provision an external balancer in front of it.
- An **Ingress controller** (Nginx Ingress, Traefik, a cloud ingress) is the L7 entry point: host- and path-based routing into the cluster.
- A **service mesh** sidecar such as Envoy adds per-request L7 balancing, retries, and mTLS between pods.

## "Design a load balancer": answer structure

1. **Clarify:** L4 or L7? Expected requests per second and connection counts? How many backends? Sticky sessions needed? TLS termination?
2. **Components:** listener, routing or algorithm engine, health checker, server registry (fed by service discovery), connection handler.
3. **Algorithm:** justify it against the workload: least connections for long-lived connections such as WebSockets, latency-aware for user-facing APIs, consistent hashing for cache affinity. Never default to round robin without saying why it fits.
4. **Scale the balancer itself:** an active-passive pair with a virtual IP, active-active behind DNS or anycast, or a managed cloud balancer.
5. **Failure handling:** health checks with thresholds, retries with backoff, outlier ejection, circuit breakers, connection draining on deploy.
6. **Observability:** request rate, p50 and p99 latency, and error rate per backend.
