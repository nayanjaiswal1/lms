"""FastAPI async lab — implement the endpoints marked TASK below.

The server runs with --reload: every save restarts it automatically.
"""
import asyncio

import httpx
from fastapi import FastAPI

app = FastAPI(title="fastapi-lab")

UPSTREAM = "http://localhost:8000"


@app.get("/")
async def index():
    return {"service": "fastapi-lab", "status": "running"}


@app.get("/api/a")
async def upstream_a():
    await asyncio.sleep(1)
    return {"value": "a"}


@app.get("/api/b")
async def upstream_b():
    await asyncio.sleep(1)
    return {"value": "b"}


@app.get("/api/c")
async def upstream_c():
    await asyncio.sleep(1)
    return {"value": "c"}


# TASK 1: add GET /health returning {"status": "ok"}


# TASK 2: add GET /aggregate that fetches /api/a, /api/b and /api/c
# CONCURRENTLY (httpx.AsyncClient + asyncio.gather) and returns
# {"results": ["a", "b", "c"]}. Sequential awaits will take ~3s and
# fail the < 2s check.
