#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-85
mkdir -p "$D/stack"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 85: Terraform against moto, a local mock of the AWS API on 127.0.0.1:5566.
Work in stack/. The aws provider is large: terraform commands take 15 to 30 seconds here.
EOF
  cat > "$D/hand-edit.sh" <<'EOF'
#!/bin/bash
# Plays a colleague who changed things by hand in the console. Run it once, then deal with the fallout.
set -e
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
Q=$(aws sqs get-queue-url --queue-name mf-dev-jobs --query QueueUrl --output text)
aws s3api put-bucket-versioning --bucket mf-dev-data --versioning-configuration Status=Suspended
aws sqs set-queue-attributes --queue-url "$Q" --attributes VisibilityTimeout=5
echo "colleague was here" | aws s3 cp - s3://mf-dev-data/keep.txt >/dev/null
echo "Done: versioning suspended, queue timeout lowered, keep.txt uploaded."
EOF
  chmod +x "$D/hand-edit.sh"
  touch "$D/.seeded"
fi
