cat > /home/labuser/work/day-74/slowest.sh <<'SH'
#!/bin/bash
# usage: slowest.sh traces.json TRACE_ID -> "NAME<TAB>SELF_MS" of the span with the largest self time
python3 - "$1" "$2" <<'PY'
import sys, json
spans = []
for rs in json.load(open(sys.argv[1]))["resourceSpans"]:
    for ss in rs["scopeSpans"]:
        for s in ss["spans"]:
            if s["traceId"] == sys.argv[2]:
                spans.append((s["spanId"], s["parentSpanId"], s["name"], round(int(s["startTimeUnixNano"]) / 1e6), round(int(s["endTimeUnixNano"]) / 1e6)))
best = None
for sid, _, name, st, en in spans:
    covered, end = 0, None
    for c in sorted((x for x in spans if x[1] == sid), key=lambda x: x[3]):
        if end is None or c[3] > end:
            covered += c[4] - c[3]; end = c[4]
        elif c[4] > end:
            covered += c[4] - end; end = c[4]
    key = (-(en - st - covered), st)
    if best is None or key < best[0]:
        best = (key, name)
print("%s\t%d" % (best[1], -best[0][0]))
PY
SH
chmod +x /home/labuser/work/day-74/slowest.sh
