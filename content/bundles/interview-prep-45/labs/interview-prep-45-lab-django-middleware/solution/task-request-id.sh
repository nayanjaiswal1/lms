cd /home/labuser/work
cat >> app/middleware.py <<'PY'

import uuid


class RequestIDMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        response = self.get_response(request)
        response["X-Request-ID"] = str(uuid.uuid4())
        return response
PY
sed -i 's|    # TASK 1: register "app.middleware.RequestIDMiddleware" here|    "app.middleware.RequestIDMiddleware",|' config/settings.py

# the dev server reloads on save: wait for it to serve the new code
sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:8000/ >/dev/null && break; sleep 1; done
true
