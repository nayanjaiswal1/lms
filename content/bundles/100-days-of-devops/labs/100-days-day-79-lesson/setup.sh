#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-79
mkdir -p "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
# The platform team's network and four existing services (Env dev x2, prod x2).
if [ "$(aws ec2 describe-instances --filters Name=tag:Seed,Values=1 --query 'length(Reservations)' --output text)" = 0 ]; then
  V=$(aws ec2 create-vpc --cidr-block 10.30.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=platform-vpc}]' --query Vpc.VpcId --output text)
  S=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.30.0.0/24 --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=platform-subnet}]' --query Subnet.SubnetId --output text)
  aws ec2 create-security-group --group-name platform-sg --description platform --vpc-id $V >/dev/null
  for spec in svc-1:dev svc-2:dev svc-3:prod svc-4:prod; do
    aws ec2 run-instances --image-id ami-785db401 --instance-type t3.micro --subnet-id $S \
      --tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=${spec%%:*}},{Key=Env,Value=${spec##*:}},{Key=Seed,Value=1}]" >/dev/null
  done
fi
