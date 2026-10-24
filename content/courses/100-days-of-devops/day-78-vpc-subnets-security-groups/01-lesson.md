---
kind: lesson
id_key: 100-days/day-78/lesson
course: 100-days-of-devops
section: day-78-vpc-subnets-security-groups
section_title: "Day 78: VPC, subnets and security groups"
section_position: 93
title: "Day 78: Plan a network: CIDR, routing and firewall rules"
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
    D=/home/labuser/work/day-78
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    true
  tasks:
  - id_key: subnets
    title: Plan and create the VPC and four subnets
    points: 25
    is_stateful: true
    description: |
      Create a VPC with the CIDR block `10.20.0.0/16` and the tag `Name=mf-vpc`. Inside it create four /24 subnets in two availability zones, each tagged with its `Name`:

      | Name | CIDR | Zone |
      |---|---|---|
      | public-a | 10.20.0.0/24 | us-east-1a |
      | public-b | 10.20.1.0/24 | us-east-1b |
      | private-a | 10.20.10.0/24 | us-east-1a |
      | private-b | 10.20.11.0/24 | us-east-1b |

      The two public subnets must also auto-assign public IPs to instances launched in them (`MapPublicIpOnLaunch`).
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      vs = ec2.describe_vpcs(Filters=[{"Name": "cidr", "Values": ["10.20.0.0/16"]}])["Vpcs"]
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vs = [v for v in vs if tag(v, "Name") == "mf-vpc"]
      if len(vs) != 1: fail("need exactly one VPC 10.20.0.0/16 tagged Name=mf-vpc, found %d" % len(vs))
      vpc = vs[0]["VpcId"]
      subs = ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]
      byname = {tag(s, "Name"): s for s in subs}

      want = {"public-a": ("10.20.0.0/24", "us-east-1a"), "public-b": ("10.20.1.0/24", "us-east-1b"),
              "private-a": ("10.20.10.0/24", "us-east-1a"), "private-b": ("10.20.11.0/24", "us-east-1b")}
      if len(subs) != 4: fail("the VPC must have exactly 4 subnets, found %d" % len(subs))
      for n, (cidr, az) in want.items():
          s = byname.get(n)
          if not s: fail("subnet tagged Name=%s not found" % n)
          if s["CidrBlock"] != cidr or s["AvailabilityZone"] != az: fail("%s must be %s in %s" % (n, cidr, az))
          pub = n.startswith("public")
          if bool(s["MapPublicIpOnLaunch"]) != pub: fail("%s: MapPublicIpOnLaunch must be %s" % (n, pub))
      PY
    hint_context: |
      Hint 1: `aws ec2 create-vpc --cidr-block 10.20.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=mf-vpc}]'` creates and tags in one call.
      Hint 2: `aws ec2 create-subnet --vpc-id VPC --cidr-block 10.20.0.0/24 --availability-zone us-east-1a --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=public-a}]'`. Keep the VPC id in a shell variable.
      Hint 3: Auto-assigned public IPs: `aws ec2 modify-subnet-attribute --subnet-id SUBNET --map-public-ip-on-launch`. Check with `aws ec2 describe-subnets --filters Name=vpc-id,Values=VPC --query 'Subnets[].[Tags[0].Value,CidrBlock,AvailabilityZone,MapPublicIpOnLaunch]' --output table`.
    explanation_context: |
      A VPC is your own private network address space; subnets carve it into smaller blocks, each living in exactly one availability zone. Spreading the same tier over two zones is what lets a service survive the loss of one data centre. The plan matters before the first command: a /16 holds 256 /24 subnets, blocks inside one VPC must not overlap, and CIDRs you may later want to connect (peering, VPN) must not overlap either. Tags are how you find things later, because the ids are random. The check reads the real subnet objects back from the API.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      for v in $(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[].VpcId' --output text); do
        for s in $(aws ec2 describe-subnets --filters Name=vpc-id,Values=$v --query 'Subnets[].SubnetId' --output text); do aws ec2 delete-subnet --subnet-id $s; done
        for g in $(aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values=$v --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 detach-internet-gateway --internet-gateway-id $g --vpc-id $v; aws ec2 delete-internet-gateway --internet-gateway-id $g; done
        for r in $(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$v --query 'RouteTables[?Associations[0].Main!=`true`].RouteTableId' --output text); do
          for a in $(aws ec2 describe-route-tables --route-table-ids $r --query 'RouteTables[].Associations[].RouteTableAssociationId' --output text); do aws ec2 disassociate-route-table --association-id $a; done
          aws ec2 delete-route-table --route-table-id $r; done
        for sg in $(aws ec2 describe-security-groups --filters Name=vpc-id,Values=$v --query 'SecurityGroups[?GroupName!=`default`].GroupId' --output text); do aws ec2 delete-security-group --group-id $sg; done
        aws ec2 delete-vpc --vpc-id $v
      done
      V=$(aws ec2 create-vpc --cidr-block 10.20.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=mf-vpc}]' --query Vpc.VpcId --output text)
      mk() { aws ec2 create-subnet --vpc-id $V --cidr-block $2 --availability-zone $3 --tag-specifications "ResourceType=subnet,Tags=[{Key=Name,Value=$1}]" --query Subnet.SubnetId --output text; }
      for s in $(mk public-a 10.20.0.0/24 us-east-1a) $(mk public-b 10.20.1.0/24 us-east-1b); do aws ec2 modify-subnet-attribute --subnet-id $s --map-public-ip-on-launch; done
      mk private-a 10.20.10.0/24 us-east-1a >/dev/null
      mk private-b 10.20.11.0/24 us-east-1b >/dev/null
  - id_key: routing
    title: Give the public subnets a route to the internet
    points: 25
    is_stateful: true
    description: |
      Create an internet gateway tagged `Name=mf-igw` and attach it to the VPC `mf-vpc`. Create a route table tagged `Name=public-rt` in the VPC with a default route (`0.0.0.0/0`) to that gateway, and associate it with the two public subnets only.

      The private subnets must have no route to any internet gateway (they keep using the VPC's main route table).
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      vs = ec2.describe_vpcs(Filters=[{"Name": "cidr", "Values": ["10.20.0.0/16"]}])["Vpcs"]
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vs = [v for v in vs if tag(v, "Name") == "mf-vpc"]
      if len(vs) != 1: fail("need exactly one VPC 10.20.0.0/16 tagged Name=mf-vpc, found %d" % len(vs))
      vpc = vs[0]["VpcId"]
      subs = ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]
      byname = {tag(s, "Name"): s for s in subs}

      igws = ec2.describe_internet_gateways(Filters=[{"Name": "attachment.vpc-id", "Values": [vpc]}])["InternetGateways"]
      if len(igws) != 1 or tag(igws[0], "Name") != "mf-igw": fail("exactly one internet gateway tagged Name=mf-igw must be attached to the VPC")
      igw = igws[0]["InternetGatewayId"]
      rts = ec2.describe_route_tables(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["RouteTables"]
      def to_igw(rt): return any(r.get("GatewayId", "").startswith("igw-") and r.get("DestinationCidrBlock") == "0.0.0.0/0" for r in rt["Routes"])
      pub = [r for r in rts if tag(r, "Name") == "public-rt"]
      if len(pub) != 1: fail("need exactly one route table tagged Name=public-rt")
      if not any(r.get("GatewayId") == igw and r.get("DestinationCidrBlock") == "0.0.0.0/0" for r in pub[0]["Routes"]): fail("public-rt needs 0.0.0.0/0 -> mf-igw")
      assoc = {a.get("SubnetId") for a in pub[0]["Associations"]}
      if assoc != {byname["public-a"]["SubnetId"], byname["public-b"]["SubnetId"]}: fail("public-rt must be associated with public-a and public-b only")
      for r in rts:
          if r is not pub[0] and to_igw(r): fail("another route table also routes to an internet gateway")
      PY
    hint_context: |
      Hint 1: The pieces: `create-internet-gateway`, `attach-internet-gateway --internet-gateway-id IGW --vpc-id VPC`, `create-route-table --vpc-id VPC`, `create-route`, `associate-route-table`.
      Hint 2: `aws ec2 create-route --route-table-id RT --destination-cidr-block 0.0.0.0/0 --gateway-id IGW`; `aws ec2 associate-route-table --route-table-id RT --subnet-id SUBNET` once per public subnet.
      Hint 3: Find the ids: `aws ec2 describe-subnets --filters Name=tag:Name,Values=public-a --query 'Subnets[0].SubnetId' --output text`. Tag with `aws ec2 create-tags --resources ID --tags Key=Name,Value=public-rt`.
    explanation_context: |
      A subnet is only "public" because its route table has a default route to an internet gateway. Each subnet is associated with exactly one route table; without an explicit association it uses the VPC's main table, which is why leaving the private subnets alone keeps them private. Routing is by longest prefix: the local route `10.20.0.0/16` handles traffic inside the VPC, and `0.0.0.0/0` catches the rest. A gateway attached to the VPC does nothing until a route points at it, and a route does nothing for a subnet that is not associated.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[0].VpcId' --output text)
      sid() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
      M=$(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$V Name=association.main,Values=true --query 'RouteTables[0].RouteTableId' --output text)
      aws ec2 delete-route --route-table-id $M --destination-cidr-block 0.0.0.0/0 >/dev/null 2>&1 || true
      for g in $(aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values=$V --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 detach-internet-gateway --internet-gateway-id $g --vpc-id $V; done
      for r in $(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$V --query 'RouteTables[?Associations[0].Main!=`true`].RouteTableId' --output text); do
        for a in $(aws ec2 describe-route-tables --route-table-ids $r --query 'RouteTables[].Associations[].RouteTableAssociationId' --output text); do aws ec2 disassociate-route-table --association-id $a; done
        aws ec2 delete-route-table --route-table-id $r; done
      for g in $(aws ec2 describe-internet-gateways --filters Name=tag:Name,Values=mf-igw --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 delete-internet-gateway --internet-gateway-id $g; done
      IGW=$(aws ec2 create-internet-gateway --tag-specifications 'ResourceType=internet-gateway,Tags=[{Key=Name,Value=mf-igw}]' --query InternetGateway.InternetGatewayId --output text)
      aws ec2 attach-internet-gateway --internet-gateway-id $IGW --vpc-id $V
      RT=$(aws ec2 create-route-table --vpc-id $V --tag-specifications 'ResourceType=route-table,Tags=[{Key=Name,Value=public-rt}]' --query RouteTable.RouteTableId --output text)
      aws ec2 create-route --route-table-id $RT --destination-cidr-block 0.0.0.0/0 --gateway-id $IGW >/dev/null
      aws ec2 associate-route-table --route-table-id $RT --subnet-id $(sid public-a) >/dev/null
      aws ec2 associate-route-table --route-table-id $RT --subnet-id $(sid public-b) >/dev/null
  - id_key: security-groups
    title: Write security group rules for a web tier and a database
    points: 25
    is_stateful: true
    description: |
      In the VPC `mf-vpc` create two security groups:

      - `web-sg`: allows TCP 80 and 443 from anywhere (`0.0.0.0/0`) and TCP 22 only from inside the VPC (`10.20.0.0/16`).
      - `db-sg`: allows TCP 5432 only from members of `web-sg` (reference the group, not an address range), and nothing else inbound.

      The check looks at the actual rules of the groups.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys, json
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      ec2 = c("ec2")
      vs = ec2.describe_vpcs(Filters=[{"Name": "cidr", "Values": ["10.20.0.0/16"]}])["Vpcs"]
      tag = lambda o, k: next((t["Value"] for t in o.get("Tags", []) if t["Key"] == k), None)
      vs = [v for v in vs if tag(v, "Name") == "mf-vpc"]
      if len(vs) != 1: fail("need exactly one VPC 10.20.0.0/16 tagged Name=mf-vpc, found %d" % len(vs))
      vpc = vs[0]["VpcId"]
      subs = ec2.describe_subnets(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["Subnets"]
      byname = {tag(s, "Name"): s for s in subs}

      sgs = {g["GroupName"]: g for g in ec2.describe_security_groups(Filters=[{"Name": "vpc-id", "Values": [vpc]}])["SecurityGroups"]}
      w = sgs.get("web-sg"); d = sgs.get("db-sg")
      if not w or not d: fail("web-sg and db-sg must both exist in mf-vpc")
      def rules(g):
          out = set()
          for p in g["IpPermissions"]:
              proto = p.get("IpProtocol")
              for r in p.get("IpRanges", []): out.add((proto, p.get("FromPort"), p.get("ToPort"), "cidr", r["CidrIp"]))
              for u in p.get("UserIdGroupPairs", []): out.add((proto, p.get("FromPort"), p.get("ToPort"), "sg", u["GroupId"]))
          return out
      if rules(w) != {("tcp", 80, 80, "cidr", "0.0.0.0/0"), ("tcp", 443, 443, "cidr", "0.0.0.0/0"), ("tcp", 22, 22, "cidr", "10.20.0.0/16")}:
          fail("web-sg inbound rules are wrong: %s" % sorted(rules(w)))
      if rules(d) != {("tcp", 5432, 5432, "sg", w["GroupId"])}:
          fail("db-sg must allow only tcp 5432 from web-sg, found: %s" % sorted(rules(d)))
      PY
    hint_context: |
      Hint 1: `aws ec2 create-security-group --group-name web-sg --description web --vpc-id VPC`. A new group has no inbound rules.
      Hint 2: `aws ec2 authorize-security-group-ingress --group-id SG --protocol tcp --port 443 --cidr 0.0.0.0/0`, one call per rule.
      Hint 3: For the database: `aws ec2 authorize-security-group-ingress --group-id DB_SG --protocol tcp --port 5432 --source-group WEB_SG_ID`. Check with `aws ec2 describe-security-groups --group-ids DB_SG --query 'SecurityGroups[0].IpPermissions'`.
    explanation_context: |
      A security group is a stateful firewall attached to network interfaces: you list what is allowed in, and replies are allowed back automatically. There are no deny rules; anything not allowed is dropped. The two habits that matter are never opening administrative or database ports to `0.0.0.0/0`, and referencing groups instead of address ranges: "database accepts 5432 from the web tier" stays true when instances are replaced and their addresses change. The check compares the exact rule set, so an extra open port or a CIDR where a group reference was needed fails.
    solution_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[0].VpcId' --output text)
      for n in db-sg web-sg; do
        g=$(aws ec2 describe-security-groups --filters Name=vpc-id,Values=$V Name=group-name,Values=$n --query 'SecurityGroups[0].GroupId' --output text)
        [ "$g" != None ] && aws ec2 delete-security-group --group-id $g
      done
      W=$(aws ec2 create-security-group --group-name web-sg --description web --vpc-id $V --query GroupId --output text)
      D=$(aws ec2 create-security-group --group-name db-sg --description db --vpc-id $V --query GroupId --output text)
      aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 80 --cidr 0.0.0.0/0 >/dev/null
      aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 443 --cidr 0.0.0.0/0 >/dev/null
      aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 22 --cidr 10.20.0.0/16 >/dev/null
      aws ec2 authorize-security-group-ingress --group-id $D --protocol tcp --port 5432 --source-group $W >/dev/null
---

A VPC (virtual private cloud) is your own slice of the provider's network. Everything else in the cloud, from servers to load balancers, lives inside one, so its design decides what can talk to what and what is reachable from the internet. Today you plan an address space, build the subnets and routing, and write the firewall rules, against the local moto mock (the `aws` tool already points at it; start it with `moto_server -H 127.0.0.1 -p 5566 &` if it is not running).

## A CIDR plan, VPC and subnets

Addresses in CIDR notation: `10.20.0.0/16` means the first 16 bits are fixed, leaving 16 bits (65,536 addresses) for hosts; `/24` leaves 256. Pick ranges from the private blocks `10.0.0.0/8`, `172.16.0.0/12` or `192.168.0.0/16`, and keep them **unique across everything you may ever connect**, because overlapping networks cannot be peered or joined by a VPN.

A common layout is one VPC, a **public** and a **private** subnet in each of two availability zones (AZs). Public subnets hold what must be reachable (load balancers, bastions); private subnets hold applications and databases. Real clouds reserve a few addresses per subnet, so a /24 gives slightly fewer than 256 usable ones.

```bash
V=$(aws ec2 create-vpc --cidr-block 10.20.0.0/16 --query Vpc.VpcId --output text)
aws ec2 create-subnet --vpc-id $V --cidr-block 10.20.0.0/24 --availability-zone us-east-1a
aws ec2 describe-subnets --filters Name=vpc-id,Values=$V --output table
```

Resource ids (`vpc-0abc...`) are random and unreadable, so tag everything with a `Name`.

[[lab-task:1]]

## Gateways and route tables

A subnet is public or private only by its **route table**. Every VPC has a **main** route table with a single `local` route for the VPC range, so instances can reach each other. Add a default route `0.0.0.0/0` pointing at an **internet gateway** (IGW) and every subnet associated with that table can talk to the internet (given a public IP). Subnets without an explicit association use the main table, which is why the safe default is that nothing is public until you say so.

```bash
IGW=$(aws ec2 create-internet-gateway --query InternetGateway.InternetGatewayId --output text)
aws ec2 attach-internet-gateway --internet-gateway-id $IGW --vpc-id $V
RT=$(aws ec2 create-route-table --vpc-id $V --query RouteTable.RouteTableId --output text)
aws ec2 create-route --route-table-id $RT --destination-cidr-block 0.0.0.0/0 --gateway-id $IGW
aws ec2 associate-route-table --route-table-id $RT --subnet-id $SUBNET
```

Private subnets that need outbound access (package updates) use a NAT gateway in a public subnet instead; inbound from the internet is still impossible.

[[lab-task:2]]

## Security groups

A **security group** is a stateful allow list attached to an instance's network interface. Inbound rules say which protocol, port and source may connect; replies are allowed automatically, and by default outbound traffic is open. There is no deny rule: you shape access by what you allow.

```bash
aws ec2 create-security-group --group-name web-sg --description web --vpc-id $V
aws ec2 authorize-security-group-ingress --group-id $SG --protocol tcp --port 443 --cidr 0.0.0.0/0
aws ec2 authorize-security-group-ingress --group-id $DB --protocol tcp --port 5432 --source-group $SG
```

The source of a rule can be a CIDR or **another security group**. Group references express intent ("the web tier may reach the database") and survive instance replacement. Reserve `0.0.0.0/0` for ports that are meant for the world (80, 443); SSH and database ports from anywhere are among the most common findings in security audits. A network ACL is a second, stateless, subnet-level filter that most designs leave at its default.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d78-q1", "type": "mcq",
    "prompt": "An instance in a private subnet must download package updates but must not be reachable from the internet. What do you add?",
    "options": [
      {"id": "a", "text": "A NAT gateway in a public subnet and a default route from the private route table to it"},
      {"id": "b", "text": "An internet gateway route in the private route table"},
      {"id": "c", "text": "A security group rule allowing 0.0.0.0/0 inbound"},
      {"id": "d", "text": "A second VPC with the same CIDR block"}
    ],
    "correct": "a",
    "explanation": "NAT lets connections that start inside reach out and receive replies, while nothing outside can open a connection in. A direct IGW route would make the subnet public." },
  { "id": "d78-q2", "type": "mcq",
    "prompt": "Two VPCs both use 10.0.0.0/16 and you now need to connect them. What is the problem?",
    "options": [
      {"id": "a", "text": "Overlapping address ranges cannot be routed between, so one network has to be renumbered"},
      {"id": "b", "text": "There is no problem, routing handles duplicates"},
      {"id": "c", "text": "Security groups block peering"},
      {"id": "d", "text": "Only /24 networks can be peered"}
    ],
    "correct": "a",
    "explanation": "A route table cannot tell which network an overlapping address belongs to. Plan one non-overlapping address scheme before the first VPC exists." }
] }
```
