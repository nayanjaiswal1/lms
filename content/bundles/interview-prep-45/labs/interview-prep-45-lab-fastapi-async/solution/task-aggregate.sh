cat >> /home/labuser/work/main.py <<'PY'


@app.get("/aggregate")
async def aggregate():
    async with httpx.AsyncClient(base_url=UPSTREAM) as client:
        responses = await asyncio.gather(*(client.get(f"/api/{name}") for name in ("a", "b", "c")))
    return {"results": [r.json()["value"] for r in responses]}
PY

# the dev server reloads on save: wait for it to serve the new code
sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:8000/ >/dev/null && break; sleep 1; done
true
