---
kind: lesson
id_key: 100-days/day-80/lesson
course: 100-days-of-devops
section: day-80-load-balancers
section_title: "Day 80: Load balancers"
section_position: 95
title: "Day 80: Target groups, listeners and path-based rules on an ALB"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-80
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    # The platform team's network and two app servers.
    if [ "$(aws ec2 describe-instances --filters Name=tag:Seed,Values=1 --query 'length(Reservations)' --output text)" = 0 ]; then
      V=$(aws ec2 create-vpc --cidr-block 10.40.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=lb-vpc}]' --query Vpc.VpcId --output text)
      A=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.40.0.0/24 --availability-zone us-east-1a --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=lb-a}]' --query Subnet.SubnetId --output text)
      aws ec2 create-subnet --vpc-id $V --cidr-block 10.40.1.0/24 --availability-zone us-east-1b --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=lb-b}]' >/dev/null
      aws ec2 create-security-group --group-name lb-sg --description lb --vpc-id $V >/dev/null
      for n in app-1 app-2; do
        aws ec2 run-instances --image-id ami-785db401 --instance-type t3.micro --subnet-id $A \
          --tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=$n},{Key=Role,Value=app},{Key=Seed,Value=1}]" >/dev/null
      done
    fi
  tasks:
  - id_key: alb-and-tg
    title: Create the target group and the load balancer
    points: 25
    is_stateful: true
    description: |
      A network `lb-vpc` with two subnets (`lb-a`, `lb-b`, different zones) and the security group `lb-sg` already exist, and two app servers `app-1` and `app-2` run there (tag `Role=app`).

      Create:

      - the target group `web-tg`: protocol HTTP, port 8080, type `instance`, in `lb-vpc`, health check path `/healthz` expecting HTTP 200
      - an application load balancer `web-alb`, internet-facing, in BOTH subnets `lb-a` and `lb-b`, with the security group `lb-sg`
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2"); elb = c("elbv2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vpc = ec2.describe_vpcs(Filters=[{"Name": "tag:Name", "Values": ["lb-vpc"]}])["Vpcs"][0]["VpcId"]
      subs = {tag(s, "Name"): s["SubnetId"] for s in ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]}
      sg = ec2.describe_security_groups(Filters=[{"Name": "group-name", "Values": ["lb-sg"]}])["SecurityGroups"][0]["GroupId"]
      def lb():
          l = [x for x in elb.describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "web-alb"]
          if not l: fail("load balancer web-alb not found")
          return l[0]
      def tg(name):
          t = [x for x in elb.describe_target_groups()["TargetGroups"] if x["TargetGroupName"] == name]
          if not t: fail("target group %s not found" % name)
          return t[0]

      t = tg("web-tg")
      if (t["Protocol"], t["Port"], t["TargetType"], t["VpcId"]) != ("HTTP", 8080, "instance", vpc): fail("web-tg must be HTTP 8080 type instance in lb-vpc")
      if t.get("HealthCheckPath") != "/healthz" or t.get("Matcher", {}).get("HttpCode") != "200": fail("web-tg health check must be /healthz expecting 200")
      l = lb()
      if l["Type"] != "application" or l["Scheme"] != "internet-facing": fail("web-alb must be an internet-facing application load balancer")
      if {z["SubnetId"] for z in l["AvailabilityZones"]} != {subs["lb-a"], subs["lb-b"]}: fail("web-alb must span lb-a and lb-b")
      if l.get("SecurityGroups") != [sg]: fail("web-alb must use the security group lb-sg")
      PY
    hint_context: |
      Hint 1: Start with the target group: `aws elbv2 create-target-group --name web-tg --protocol HTTP --port 8080 --vpc-id VPC --health-check-path /healthz --matcher HttpCode=200`. The target type defaults to `instance`.
      Hint 2: The load balancer needs ids: `aws ec2 describe-subnets --filters Name=tag:Name,Values=lb-a --query 'Subnets[0].SubnetId' --output text`, same for lb-b, and `describe-security-groups --filters Name=group-name,Values=lb-sg`.
      Hint 3: `aws elbv2 create-load-balancer --name web-alb --subnets SUBNET_A SUBNET_B --security-groups SG --scheme internet-facing --type application`. Verify with `aws elbv2 describe-load-balancers`.
    explanation_context: |
      An application load balancer (ALB) is the front door of a service: it terminates HTTP, spreads requests across healthy targets, and removes failing targets automatically. Three objects work together. The **load balancer** lives in at least two subnets in different zones so that losing a zone does not lose the front door. A **target group** is the pool of backends plus the health check that decides who is healthy. **Listeners** (next task) connect a port on the load balancer to a target group. A health check that asks for a path your application really serves (`/healthz`) is far better than a TCP check on the port, which stays green while the app is broken.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
      SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
      sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
      lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
      tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
      L=$(lbarn); [ "$L" != None ] && aws elbv2 delete-load-balancer --load-balancer-arn $L
      T=$(tgarn web-tg); [ "$T" != None ] && aws elbv2 delete-target-group --target-group-arn $T
      aws elbv2 create-target-group --name web-tg --protocol HTTP --port 8080 --vpc-id $V --health-check-path /healthz --matcher HttpCode=200 >/dev/null
      aws elbv2 create-load-balancer --name web-alb --subnets $(sub lb-a) $(sub lb-b) --security-groups $SG --scheme internet-facing --type application >/dev/null
  - id_key: listener-targets
    title: Add the listener and register the app servers
    points: 25
    is_stateful: true
    description: |
      Add an HTTP listener on port 80 to `web-alb` whose default action forwards to `web-tg`. Register the two instances tagged `Role=app` as targets of `web-tg` (select them with a tag filter, not by typing ids).
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2"); elb = c("elbv2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vpc = ec2.describe_vpcs(Filters=[{"Name": "tag:Name", "Values": ["lb-vpc"]}])["Vpcs"][0]["VpcId"]
      subs = {tag(s, "Name"): s["SubnetId"] for s in ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]}
      sg = ec2.describe_security_groups(Filters=[{"Name": "group-name", "Values": ["lb-sg"]}])["SecurityGroups"][0]["GroupId"]
      def lb():
          l = [x for x in elb.describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "web-alb"]
          if not l: fail("load balancer web-alb not found")
          return l[0]
      def tg(name):
          t = [x for x in elb.describe_target_groups()["TargetGroups"] if x["TargetGroupName"] == name]
          if not t: fail("target group %s not found" % name)
          return t[0]

      l = lb(); t = tg("web-tg")
      ls = elb.describe_listeners(LoadBalancerArn=l["LoadBalancerArn"])["Listeners"]
      http = [x for x in ls if x["Port"] == 80 and x["Protocol"] == "HTTP"]
      if len(http) != 1: fail("web-alb needs one HTTP listener on port 80")
      acts = http[0]["DefaultActions"]
      if len(acts) != 1 or acts[0]["Type"] != "forward" or acts[0].get("TargetGroupArn") != t["TargetGroupArn"]: fail("the default action must forward to web-tg")
      want = set()
      for r in ec2.describe_instances(Filters=[{"Name": "tag:Role", "Values": ["app"]}, {"Name": "instance-state-name", "Values": ["running"]}])["Reservations"]:
          want |= {i["InstanceId"] for i in r["Instances"]}
      got = {d["Target"]["Id"] for d in elb.describe_target_health(TargetGroupArn=t["TargetGroupArn"])["TargetHealthDescriptions"]}
      if len(want) != 2 or got != want: fail("web-tg must have exactly the two Role=app instances registered")
      PY
    hint_context: |
      Hint 1: `aws elbv2 create-listener --load-balancer-arn LB --protocol HTTP --port 80 --default-actions Type=forward,TargetGroupArn=TG`.
      Hint 2: Instance ids by tag: `aws ec2 describe-instances --filters Name=tag:Role,Values=app --query 'Reservations[].Instances[].InstanceId' --output text`.
      Hint 3: `aws elbv2 register-targets --target-group-arn TG --targets Id=i-aaa Id=i-bbb`. Check with `aws elbv2 describe-target-health --target-group-arn TG`.
    explanation_context: |
      The listener is the rule "traffic arriving on port 80 goes to this target group unless something more specific matches". Registering targets is separate from creating the group, and with instance targets the port defaults to the group's port. In production you would let an autoscaling group register and deregister instances for you; registering by hand, or from a tag query as here, is how you find out what an autoscaling group is automating. The mock reports every target as healthy; a real load balancer would only send traffic once health checks pass.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
      SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
      sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
      lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
      tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
      L=$(lbarn); T=$(tgarn web-tg)
      for x in $(aws elbv2 describe-listeners --load-balancer-arn $L --query 'Listeners[].ListenerArn' --output text); do aws elbv2 delete-listener --listener-arn $x; done
      aws elbv2 create-listener --load-balancer-arn $L --protocol HTTP --port 80 --default-actions Type=forward,TargetGroupArn=$T >/dev/null
      OLD=$(aws elbv2 describe-target-health --target-group-arn $T --query 'TargetHealthDescriptions[].Target.Id' --output text)
      for i in $OLD; do aws elbv2 deregister-targets --target-group-arn $T --targets Id=$i; done
      IDS=$(aws ec2 describe-instances --filters Name=tag:Role,Values=app Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text)
      aws elbv2 register-targets --target-group-arn $T --targets $(for i in $IDS; do printf 'Id=%s ' $i; done)
  - id_key: rules
    title: Route by path with listener rules
    points: 25
    is_stateful: true
    description: |
      Create a second target group `api-tg` (HTTP, port 9090, in `lb-vpc`, health check `/healthz`). Then add two rules to the port 80 listener of `web-alb`:

      - priority 10: requests whose path matches `/api/*` are forwarded to `api-tg`
      - priority 5: requests whose path matches `/admin/*` get a fixed response with status 403, content type `text/plain` and body `denied`

      Everything else must still go to `web-tg` through the default action.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2"); elb = c("elbv2")
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vpc = ec2.describe_vpcs(Filters=[{"Name": "tag:Name", "Values": ["lb-vpc"]}])["Vpcs"][0]["VpcId"]
      subs = {tag(s, "Name"): s["SubnetId"] for s in ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]}
      sg = ec2.describe_security_groups(Filters=[{"Name": "group-name", "Values": ["lb-sg"]}])["SecurityGroups"][0]["GroupId"]
      def lb():
          l = [x for x in elb.describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "web-alb"]
          if not l: fail("load balancer web-alb not found")
          return l[0]
      def tg(name):
          t = [x for x in elb.describe_target_groups()["TargetGroups"] if x["TargetGroupName"] == name]
          if not t: fail("target group %s not found" % name)
          return t[0]

      l = lb(); a = tg("api-tg"); w = tg("web-tg")
      if (a["Protocol"], a["Port"], a["VpcId"]) != ("HTTP", 9090, vpc) or a.get("HealthCheckPath") != "/healthz": fail("api-tg must be HTTP 9090 in lb-vpc with health check /healthz")
      ls = [x for x in elb.describe_listeners(LoadBalancerArn=l["LoadBalancerArn"])["Listeners"] if x["Port"] == 80]
      if len(ls) != 1: fail("no listener on port 80")
      rules = elb.describe_rules(ListenerArn=ls[0]["ListenerArn"])["Rules"]
      dflt = [r for r in rules if r["IsDefault"]][0]
      if dflt["Actions"][0].get("TargetGroupArn") != w["TargetGroupArn"]: fail("the default action must still forward to web-tg")
      named = {r["Priority"]: r for r in rules if not r["IsDefault"]}
      if set(named) != {"5", "10"}: fail("expected exactly the rules with priorities 5 and 10, found %s" % sorted(named))
      def paths(r): return [v for cnd in r["Conditions"] if cnd["Field"] == "path-pattern" for v in (cnd.get("Values") or cnd.get("PathPatternConfig", {}).get("Values", []))]
      r10, r5 = named["10"], named["5"]
      if paths(r10) != ["/api/*"] or len(r10["Actions"]) != 1 or r10["Actions"][0]["Type"] != "forward" or r10["Actions"][0].get("TargetGroupArn") != a["TargetGroupArn"]: fail("priority 10 must forward /api/* to api-tg")
      fr = r5["Actions"][0].get("FixedResponseConfig", {}) if len(r5["Actions"]) == 1 else {}
      if paths(r5) != ["/admin/*"] or r5["Actions"][0]["Type"] != "fixed-response" or fr.get("StatusCode") != "403" or fr.get("ContentType") != "text/plain" or fr.get("MessageBody") != "denied":
          fail("priority 5 must answer /admin/* with fixed-response 403 text/plain denied")
      PY
    hint_context: |
      Hint 1: `aws elbv2 create-target-group --name api-tg --protocol HTTP --port 9090 --vpc-id VPC --health-check-path /healthz`. Get the listener ARN with `aws elbv2 describe-listeners --load-balancer-arn LB`.
      Hint 2: `aws elbv2 create-rule --listener-arn LISTENER --priority 10 --conditions Field=path-pattern,Values=/api/* --actions Type=forward,TargetGroupArn=API_TG`.
      Hint 3: For the fixed response pass JSON, which avoids shell quoting trouble: `--actions '[{"Type":"fixed-response","FixedResponseConfig":{"StatusCode":"403","ContentType":"text/plain","MessageBody":"denied"}}]'`. Inspect with `aws elbv2 describe-rules --listener-arn LISTENER`.
    explanation_context: |
      Rules are evaluated in priority order, lowest number first, and the first rule whose conditions all match decides; the default action catches the rest. That makes priorities part of the design: leave gaps (5, 10, 20) so a later rule fits in between without renumbering, and put the more specific or the more protective rule first. Path routing lets one load balancer front many services, which is cheaper than one per service; host-header conditions do the same by name. A fixed response answers directly from the load balancer, handy for maintenance pages and for blocking paths that must never reach the application.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
      SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
      sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
      lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
      tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
      L=$(lbarn)
      LS=$(aws elbv2 describe-listeners --load-balancer-arn $L --query 'Listeners[?Port==`80`].ListenerArn|[0]' --output text)
      for r in $(aws elbv2 describe-rules --listener-arn $LS --query 'Rules[?IsDefault==`false`].RuleArn' --output text); do aws elbv2 delete-rule --rule-arn $r; done
      A=$(tgarn api-tg); [ "$A" != None ] && aws elbv2 delete-target-group --target-group-arn $A
      A=$(aws elbv2 create-target-group --name api-tg --protocol HTTP --port 9090 --vpc-id $V --health-check-path /healthz --query 'TargetGroups[0].TargetGroupArn' --output text)
      aws elbv2 create-rule --listener-arn $LS --priority 10 --conditions Field=path-pattern,Values='/api/*' --actions Type=forward,TargetGroupArn=$A >/dev/null
      aws elbv2 create-rule --listener-arn $LS --priority 5 --conditions Field=path-pattern,Values='/admin/*' \
        --actions '[{"Type":"fixed-response","FixedResponseConfig":{"StatusCode":"403","ContentType":"text/plain","MessageBody":"denied"}}]' >/dev/null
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
