mkdir -p /home/labuser/work/stack && cd /home/labuser/work/stack
cat > compose.yaml <<'EOF'
services:
  api:
    image: python:3.12-alpine
    network_mode: host
    command: ["python3", "-m", "http.server", "8001"]
    environment:
      APP_ENV: ${APP_ENV:-dev}
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8001/"]
      interval: 3s
      timeout: 2s
      retries: 5
  web:
    image: nginx:1.27-alpine
    network_mode: host
    depends_on:
      api:
        condition: service_healthy
EOF
docker compose up -d
