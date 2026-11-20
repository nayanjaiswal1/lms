cat > /home/labuser/work/day-30/stack/compose.yaml <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports: ["8080:80"]
    depends_on: [api]
    restart: unless-stopped
  api:
    image: python:3.12-alpine
    command: ["python", "-m", "http.server", "5000"]
    ports: ["8081:5000"]
    networks: [backnet]
    depends_on:
      db:
        condition: service_healthy
  db:
    image: busybox:1.36
    command: ["sh", "-c", "sleep 600"]
    environment:
      DB_PASS: ${DB_PASS:-changeme-local-only}
    healthcheck:
      test: ["CMD-SHELL", "true"]
      interval: 2s
      timeout: 1s
      retries: 5
    volumes:
      - data:/var/lib/db
volumes:
  data:
networks:
  backnet:
EOT
