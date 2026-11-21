cd /home/labuser/work
cat >> app/views.py <<'PY'


def health(request):
    return JsonResponse({"status": "ok"})
PY
sed -i 's|    # TASK 3: route views.health at "health/"|    path("health/", views.health),|' config/urls.py

# the dev server reloads on save: wait for it to serve the new code
sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:8000/ >/dev/null && break; sleep 1; done
true
