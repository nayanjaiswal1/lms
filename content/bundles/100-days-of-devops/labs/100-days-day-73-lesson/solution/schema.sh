cat > /home/labuser/work/day-73/schema.jq <<'JQ'
type == "object"
and (.ts | type == "string" and test("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?Z$"))
and (.level | IN("DEBUG", "INFO", "WARN", "ERROR"))
and (.msg | type == "string" and length > 0)
and (.request_id | type == "string" and test("^[0-9a-f]{16}$"))
and ((has("duration_ms") | not) or (.duration_ms | type == "number" and . >= 0))
JQ
