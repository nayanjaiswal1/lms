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
