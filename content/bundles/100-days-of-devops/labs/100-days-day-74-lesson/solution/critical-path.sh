cat > /home/labuser/work/day-74/critical-path.sh <<'SH'
#!/bin/bash
# usage: critical-path.sh traces.json TRACE_ID -> span names from the root down, following the child that ends last
python3 - "$1" "$2" <<'PY'
import sys, json
spans = []
for rs in json.load(open(sys.argv[1]))["resourceSpans"]:
    for ss in rs["scopeSpans"]:
        for s in ss["spans"]:
            if s["traceId"] == sys.argv[2]:
                spans.append(s)
roots = [s for s in spans if not s["parentSpanId"]]
cur = roots[0] if roots else None
while cur:
    print(cur["name"])
    kids = [s for s in spans if s["parentSpanId"] == cur["spanId"]]
    cur = max(kids, key=lambda s: int(s["endTimeUnixNano"])) if kids else None
PY
SH
chmod +x /home/labuser/work/day-74/critical-path.sh