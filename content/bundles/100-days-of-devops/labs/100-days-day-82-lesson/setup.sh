#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-82
mkdir -p "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
# The three consumers already exist; the student wires them to a topic.
for q in billing-q shipping-q eu-q; do aws sqs create-queue --queue-name $q >/dev/null; done
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 82 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
The queues billing-q, shipping-q and eu-q already exist. Account id: 123456789012, region us-east-1.
Queue ARN pattern: arn:aws:sqs:us-east-1:123456789012:NAME
EOF
  touch "$D/.seeded"
fi
