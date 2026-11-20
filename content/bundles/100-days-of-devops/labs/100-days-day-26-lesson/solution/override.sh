cd /home/labuser/work/day-26/layers
docker compose -f compose.yaml down -t 0 >/dev/null 2>&1 || true
cat > compose.prod.yaml <<'EOT'
services:
  web:
    image: localhost:5000/myapp:1.1
    ports: !override
      - "80:80"
    environment:
      LOG_LEVEL: warn
    restart: always
    deploy:
      resources:
        limits:
          memory: 256m
EOT