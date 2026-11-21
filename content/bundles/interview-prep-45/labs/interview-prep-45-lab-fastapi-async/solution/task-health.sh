cat >> /home/labuser/work/main.py <<'PY'


@app.get("/health")
async def health():
    return {"status": "ok"}
PY

# the dev server reloads on save: wait for it to serve the new code
sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:8000/ >/dev/null && break; sleep 1; done
true
