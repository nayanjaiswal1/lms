#!/usr/bin/env bash
# scripts/cpu-room.sh <millicores> — fail unless the cluster can still reserve that much CPU on one node. A deploy restarts
# Postgres while the new app pods are already asking for room; on a full node they take its place and it stays down.
set -euo pipefail
want="${1:?usage: cpu-room.sh <millicores>}"
free="$({ kubectl get nodes -o json; kubectl get pods -A -o json; } | python3 -c '
import json, sys
def milli(v): return int(v[:-1]) if v.endswith("m") else int(float(v) * 1000)
d, text = json.JSONDecoder(), sys.stdin.read()
nodes, end = d.raw_decode(text)
pods = json.loads(text[end:])
free = {n["metadata"]["name"]: milli(n["status"]["allocatable"]["cpu"]) for n in nodes["items"]}
for p in pods["items"]:
    if p["status"].get("phase") in ("Succeeded", "Failed"): continue
    node = p["spec"].get("nodeName") or max(free, key=free.get)
    free[node] -= sum(milli(c.get("resources", {}).get("requests", {}).get("cpu", "0")) for c in p["spec"]["containers"])
print(max(free.values()))')"
(( free >= want )) || { echo "only ${free}m of CPU is free to reserve, ${want}m needed: wait for running labs to end, or stop a staging copy (bash scripts/staging.sh down)" >&2; exit 1; }
