cd /home/labuser/work/day-26/stack
docker compose -p stack down -t 0 >/dev/null 2>&1 || true
cat > compose.yaml <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports:
      - "8080:80"
    depends_on:
      - api
    restart: unless-stopped
  api:
    build: ./api
    environment:
      APP_ENV: production
    depends_on:
      - cache
    restart: unless-stopped
  cache:
    image: busybox:1.36
    command: ["sh", "-c", "while true; do echo PONG | nc -l -p 6379; done"]
    restart: unless-stopped
EOT
