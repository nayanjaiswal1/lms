cd /home/labuser/work/day-26/profiles
docker compose --profile debug down -t 0 >/dev/null 2>&1 || true
cat > compose.yaml <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports:
      - "8080:80"
  worker:
    image: busybox:1.36
    command: ["sh", "-c", "echo worker up; sleep 3600"]
  debug:
    image: busybox:1.36
    profiles: ["debug"]
    command: ["sleep", "3600"]
EOT
