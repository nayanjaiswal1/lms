D=/home/labuser/work/day-73
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
F=$D/schema.jq
[ -s "$F" ] || exit 1
ok() { jq -e -f "$F" <<<"$1" >/dev/null 2>&1; }
good=(
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00.123Z","level":"ERROR","msg":"db down","request_id":"fedcba9876543210","duration_ms":12.5,"user":"bob"}'
 '{"ts":"2030-12-31T23:59:59Z","level":"DEBUG","msg":"x","request_id":"00000000000000ff","duration_ms":0}'
 '{"ts":"2025-06-01T12:00:00Z","level":"WARN","msg":"slow","request_id":"aaaaaaaaaaaaaaaa"}'
)
bad=(
 '{"level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"info","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"FATAL","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":1748779200,"level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01 12:00:00","level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"","request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":42,"request_id":"0123456789abcdef"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789ABCDEF"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"abc"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":12345678}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef","duration_ms":"12"}'
 '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef","duration_ms":-1}'
 '"just a string"'
 '[1,2,3]'
)
for l in "${good[@]}"; do ok "$l" || exit 1; done
for l in "${bad[@]}"; do ok "$l" && exit 1; done
exit 0
