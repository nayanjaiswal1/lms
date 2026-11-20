cat > /home/labuser/work/day-74/flatten.jq <<'JQ'
.resourceSpans[]
| (.resource.attributes[] | select(.key == "service.name") | .value.stringValue) as $svc
| .scopeSpans[].spans[]
| {trace: .traceId, span: .spanId,
   parent: (if .parentSpanId == "" then null else .parentSpanId end),
   service: $svc, name: .name,
   ms: (((.endTimeUnixNano | tonumber) - (.startTimeUnixNano | tonumber)) / 1000000 | round),
   error: (.status.code == 2)}
JQ
