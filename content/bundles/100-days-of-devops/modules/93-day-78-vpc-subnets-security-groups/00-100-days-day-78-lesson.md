---
kind: lesson
stable_key: 100-days/day-78/lesson
course: 100-days-of-devops
section: day-78-vpc-subnets-security-groups
section_title: 'Day 78: VPC, subnets and security groups'
section_position: 93
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 78: Plan a network: CIDR, routing and firewall rules'
estimated_minutes: 50
source:
  - original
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
