cd /home/labuser/work
cat >> app/middleware.py <<'PY'

import time


class ResponseTimeMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        start = time.monotonic()
        response = self.get_response(request)
        response["X-Response-Time-Ms"] = str(int((time.monotonic() - start) * 1000))
        return response
PY
sed -i 's|    # TASK 2: register "app.middleware.ResponseTimeMiddleware" here|    "app.middleware.ResponseTimeMiddleware",|' config/settings.py

# the dev server reloads on save: wait for it to serve the new code
sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:8000/ >/dev/null && break; sleep 1; done
true
