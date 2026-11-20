#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-81
mkdir -p "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
# The platform team's zone (www still has the old address and a one-day TTL) and a load balancer.
if [ "$(aws route53 list-hosted-zones --query "length(HostedZones[?Name=='mf-demo.test.'])" --output text)" = 0 ]; then
  Z=$(aws route53 create-hosted-zone --name mf-demo.test --caller-reference seed-81 --query HostedZone.Id --output text)
  aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch \
    '{"Changes":[{"Action":"CREATE","ResourceRecordSet":{"Name":"www.mf-demo.test","Type":"A","TTL":86400,"ResourceRecords":[{"Value":"203.0.113.10"}]}}]}' >/dev/null
fi
if [ "$(aws elbv2 describe-load-balancers --query "length(LoadBalancers[?LoadBalancerName=='edge-alb'])" --output text)" = 0 ]; then
  V=$(aws ec2 create-vpc --cidr-block 10.50.0.0/16 --query Vpc.VpcId --output text)
  A=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.50.0.0/24 --availability-zone us-east-1a --query Subnet.SubnetId --output text)
  B=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.50.1.0/24 --availability-zone us-east-1b --query Subnet.SubnetId --output text)
  aws elbv2 create-load-balancer --name edge-alb --subnets $A $B --type application >/dev/null
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF2'
Day 81 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
The hosted zone mf-demo.test and a load balancer called edge-alb already exist.
Nothing here touches a real account or the real DNS.
EOF2
  touch "$D/.seeded"
fi
