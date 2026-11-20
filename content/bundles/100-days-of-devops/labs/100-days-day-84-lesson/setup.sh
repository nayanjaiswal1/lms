#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-84
mkdir -p "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
# A grown-up account: some resources follow the standard, most do not.
if [ "$(aws ec2 describe-instances --filters Name=tag:Seed,Values=1 --query 'length(Reservations)' --output text)" = 0 ]; then
  inst() { aws ec2 run-instances --image-id ami-785db401 --instance-type "$1" --tag-specifications "ResourceType=instance,Tags=[$2]" --query 'Instances[0].InstanceId' --output text; }
  API=$(inst t3.micro '{Key=Name,Value=api-1},{Key=Env,Value=prod},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100},{Key=Seed,Value=1}')
  inst t3.micro '{Key=Name,Value=web-1},{Key=Env,Value=prod},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100},{Key=Seed,Value=1}' >/dev/null
  inst t3.micro '{Key=Name,Value=batch-1},{Key=Env,Value=dev},{Key=Seed,Value=1}' >/dev/null
  ML=$(inst t3.micro '{Key=Name,Value=ml-train-1},{Key=Env,Value=dev},{Key=team,Value=ml},{Key=Seed,Value=1}')
  aws ec2 create-tags --resources $ML --tags '[{"Key":"CostCenter","Value":""}]'
  MYS=$(aws ec2 run-instances --image-id ami-785db401 --instance-type t3.nano --query 'Instances[0].InstanceId' --output text)
  for b in "mf-logs-84:" "mf-data-84:{Key=Name,Value=mf-data-84},{Key=Team,Value=payments},{Key=CostCenter,Value=cc-100}" "mf-ml-84:{Key=Name,Value=mf-ml-84},{Key=Team,Value=ml}"; do
    aws s3api create-bucket --bucket "${b%%:*}" >/dev/null
    [ -n "${b#*:}" ] && aws s3api put-bucket-tagging --bucket "${b%%:*}" --tagging "TagSet=[${b#*:}]"
  done
  vol() { aws ec2 create-volume --availability-zone us-east-1a --size "$1" --tag-specifications "ResourceType=volume,Tags=[$2,{Key=Seed,Value=1}]" --query VolumeId --output text; }
  V=$(vol 20 '{Key=Name,Value=api-1-data},{Key=Team,Value=payments}')
  aws ec2 attach-volume --volume-id $V --instance-id $API --device /dev/sdf >/dev/null
  vol 50 '{Key=Name,Value=scratch-1}' >/dev/null
  vol 30 '{Key=Name,Value=tmp-restore}' >/dev/null
  vol 10 '{Key=Name,Value=old-batch-disk},{Key=Env,Value=dev}' >/dev/null
  vol 100 '{Key=Name,Value=ml-checkpoints},{Key=Team,Value=ml},{Key=Keep,Value=true}' >/dev/null
  snap() { aws ec2 create-snapshot --volume-id $V --tag-specifications "ResourceType=snapshot,Tags=[{Key=Name,Value=$1},{Key=ExpireOn,Value=$2}$3,{Key=Seed,Value=1}]" >/dev/null; }
  snap db-2024-01 2025-02-01 ''
  snap db-2024-06 2025-07-01 ''
  snap db-2026-09 2027-03-01 ''
  snap legal-hold-2024 2025-01-01 ',{Key=Keep,Value=true}'
  rm -f "$D/owners.csv"
  printf '%s\n' 'resource,team,cost_center' 'batch-1,data,cc-300' 'ml-train-1,ml,cc-200' "$MYS,platform,cc-900" 'mf-logs-84,platform,cc-900' 'mf-ml-84,ml,cc-200' > "$D/owners.csv"
  cp "$D/owners.csv" "$D/.orig/owners.csv"
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 84 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
Tagging standard: every instance and bucket needs the keys Team and CostCenter (exact spelling, non-empty).
owners.csv says who owns the resources that break the standard.
EOF
  touch "$D/.seeded"
fi
