cd /home/labuser/work/day-27/networks
docker compose down -t 0 >/dev/null 2>&1 || true
cat > compose.yaml <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports: ["8080:80"]
    networks: [frontend]
  api:
    image: python:3.12-alpine
    command: ["python", "-m", "http.server", "5000"]
    networks: [frontend, backend]
  db:
    image: lab-db:1
    networks: [backend]
networks:
  frontend:
  backend:
    internal: true
EOT
