#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-83
mkdir -p "$D/src" "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/src/handler.py" <<'EOF'
import json
import os


def handle(event, context):
    bodies = [json.loads(r["body"]) for r in event.get("Records", [])]
    return {
        "queue": os.environ["QUEUE_NAME"],
        "processed": len(bodies),
        "total": sum(b.get("amount", 0) for b in bodies),
    }
EOF
  cat > "$D/README.txt" <<'EOF'
Day 83 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
The mock stores functions but never runs them (no container runtime), so
nothing here can be "invoked": the checks read what you configured and
run your handler locally from the zip you built.
EOF
  touch "$D/.seeded"
fi
