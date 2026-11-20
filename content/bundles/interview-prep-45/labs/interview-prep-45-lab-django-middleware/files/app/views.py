import time

from django.http import JsonResponse


def index(request):
    return JsonResponse({"service": "django-lab", "status": "running"})


def slow(request):
    time.sleep(0.3)
    return JsonResponse({"slept_ms": 300})


# TASK 3: add a `health` view that returns JsonResponse({"status": "ok"})
