---
kind: lesson
stable_key: 100-days/day-80/lesson
course: 100-days-of-devops
section: day-80-load-balancers
section_title: 'Day 80: Load balancers'
section_position: 95
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 80: Target groups, listeners and path-based rules on an ALB'
estimated_minutes: 50
source:
  - original
---

One server is a single point of failure and a ceiling on traffic. A load balancer puts a stable address in front of several servers, checks their health and removes the broken ones, and can route different URLs to different services. Today you build an application load balancer (ALB) in the local moto mock: target group, listener and routing rules. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

## Target groups and the load balancer

The Elastic Load Balancing v2 API (`aws elbv2`) has three building blocks. A **target group** is a set of backends (instances, IP addresses or functions) with a protocol, a port and a **health check**. A **load balancer** is the network entry point: an ALB understands HTTP (layer 7), a network load balancer forwards TCP/UDP (layer 4). A **listener** binds a protocol and port on the load balancer to actions.

```bash
TG=$(aws elbv2 create-target-group --name web-tg --protocol HTTP --port 8080 --vpc-id $V \
       --health-check-path /healthz --matcher HttpCode=200 --query 'TargetGroups[0].TargetGroupArn' --output text)
aws elbv2 create-load-balancer --name web-alb --subnets $SUBNET_A $SUBNET_B \
       --security-groups $SG --scheme internet-facing --type application
```

Give the balancer subnets in at least two zones. `internet-facing` gets public addresses; `internal` is only reachable inside the VPC. The security group of the balancer is the first firewall: allow 80/443 from the world there, and let the instances accept their port only from the balancer's group (day 78).

[[lab-task:1]]

## Listeners and targets

A listener says what happens to traffic that arrives on a port. The **default action** is usually `forward` to a target group; it can also `redirect` (HTTP to HTTPS is the classic) or return a **fixed response**. Targets are registered with the group, and the balancer sends requests only to the ones whose health check passes; a target that starts failing is taken out of rotation, and put back when it recovers.

```bash
aws elbv2 create-listener --load-balancer-arn $LB --protocol HTTP --port 80 \
       --default-actions Type=forward,TargetGroupArn=$TG
aws elbv2 register-targets --target-group-arn $TG --targets Id=i-0aaa Id=i-0bbb
aws elbv2 describe-target-health --target-group-arn $TG
```

Health check settings (path, interval, healthy and unhealthy thresholds) trade detection speed against flapping: too sensitive and one slow response ejects a healthy server, too lax and users see errors for a minute. The mock marks everything healthy, but the fields are stored and returned like the real service.

[[lab-task:2]]

## Routing rules and priorities

Rules let one listener serve several backends. A rule has **conditions** (path pattern, host header, HTTP method, header, source IP) and **actions**, and a numeric **priority**. Rules are tried from the lowest priority number upward; the first match wins and the default action handles anything unmatched.

```bash
aws elbv2 create-rule --listener-arn $L --priority 10 \
      --conditions Field=path-pattern,Values='/api/*' \
      --actions Type=forward,TargetGroupArn=$API_TG
aws elbv2 describe-rules --listener-arn $L
```

Quote patterns containing `*` so the shell does not expand them. Space priorities out (5, 10, 20) so rules can be inserted later. When a rule's action needs nested fields, such as a fixed response, pass the actions as JSON instead of the shorthand syntax. Because the first match wins, put the rule that blocks or restricts something before a broader rule that would otherwise let the request through.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d80-q1", "type": "mcq",
    "prompt": "A listener has a rule at priority 20 for path /* sending traffic to the blog service and a rule at priority 30 for /api/* sending traffic to the API service. Requests to /api/orders reach the blog. Why?",
    "options": [
      {"id": "a", "text": "Rules are evaluated by ascending priority and the first match wins, so /* at 20 catches the request before the 30 rule is looked at"},
      {"id": "b", "text": "The API target group is unhealthy"},
      {"id": "c", "text": "Listener rules are evaluated in alphabetical order of the path"},
      {"id": "d", "text": "The longest matching path always wins"}
    ],
    "correct": "a",
    "explanation": "There is no longest-prefix logic: the lowest priority number that matches decides. Give the specific rule the smaller number." },
  { "id": "d80-q2", "type": "mcq",
    "prompt": "Why does a load balancer need subnets in at least two availability zones?",
    "options": [
      {"id": "a", "text": "So the entry point and its capacity survive the loss of one zone"},
      {"id": "b", "text": "Because one subnet cannot hold a listener"},
      {"id": "c", "text": "To double the number of requests per second"},
      {"id": "d", "text": "Because health checks only work across zones"}
    ],
    "correct": "a",
    "explanation": "Zone redundancy is the point: if one zone fails the balancer keeps serving through the other. Backends should be spread over the same zones." }
] }
```
