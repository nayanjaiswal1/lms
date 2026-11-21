# one untimed call first: the first request after a reload pays for imports and connection set-up, not for (non-)concurrency
curl -s --max-time 8 http://localhost:8000/aggregate >/dev/null 2>&1
start=$(date +%s%N)
body=$(curl -sf --max-time 8 http://localhost:8000/aggregate) || { echo "GET /aggregate failed — is the route implemented?"; exit 1; }
end=$(date +%s%N)
echo "$body" | jq -e '(.results | sort) == ["a","b","c"]' >/dev/null || { echo "GET /aggregate returned '$body' — expected {\"results\": [\"a\",\"b\",\"c\"]}"; exit 1; }
elapsed_ms=$(( (end - start) / 1000000 ))
if [ "$elapsed_ms" -ge 2000 ]; then echo "GET /aggregate took ${elapsed_ms} ms — the three upstream calls must run concurrently (asyncio.gather), not sequentially"; exit 1; fi
