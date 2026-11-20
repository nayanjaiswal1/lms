Implement `ResponseTimeMiddleware` in `app/middleware.py` and register it.
Every response must include an `X-Response-Time-Ms` header; for
`GET /slow/` (which sleeps 300 ms) the value must be at least 200.
