import os
from pathlib import Path

BASE_DIR = Path(__file__).resolve().parent.parent

SECRET_KEY = os.environ.get("DJANGO_SECRET_KEY", "lab-sandbox-only-key")
DEBUG = True
ALLOWED_HOSTS = ["*"]

INSTALLED_APPS = []

MIDDLEWARE = [
    "django.middleware.common.CommonMiddleware",
    # TASK 1: register "app.middleware.RequestIDMiddleware" here
    # TASK 2: register "app.middleware.ResponseTimeMiddleware" here
]

ROOT_URLCONF = "config.urls"
DATABASES = {}
USE_TZ = True
