body=$(curl -sf http://localhost:8000/health) || { echo "GET /health failed — did you add the route to main.py?"; exit 1; }
echo "$body" | jq -e '.status == "ok"' >/dev/null || { echo "GET /health returned '$body' — expected {\"status\": \"ok\"}"; exit 1; }
