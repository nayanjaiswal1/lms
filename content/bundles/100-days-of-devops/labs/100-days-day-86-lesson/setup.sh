#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-86
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  mkdir -p "$D/app"
  cat > "$D/app/requirements.txt" <<'EOT'
requests==2.19.0
PyYAML==5.1
Jinja2==2.10
EOT
  cat > "$D/app/main.py" <<'EOT'
import requests, yaml
from jinja2 import Template

def render(path, name):
    cfg = yaml.safe_load(open(path))
    return Template(cfg["greeting"]).render(name=name)

if __name__ == "__main__":
    print(render("config.yaml", "world"))
EOT
  printf 'greeting: "Hello {{ name }}"\n' > "$D/app/config.yaml"
  cat > "$D/app/Dockerfile" <<'EOT'
FROM python:latest
ADD . /app
WORKDIR /app
RUN pip install -r requirements.txt
EXPOSE 8000
CMD ["python", "main.py"]
EOT
  cp -a "$D/app" "$D/.orig/app"
  cat > "$D/README.txt" <<'EOT'
Day 86: scan the project in app/ with trivy. The vulnerability database is
baked into this lab, so every scan runs offline (use --skip-db-update).
EOT
  touch "$D/.seeded"
fi
