cat > /home/labuser/work/day-29/runtime/compose.yaml <<'EOT'
services:
  app:
    image: python:3.12-alpine
    command: ["python", "/srv/server.py"]
    user: "10001:10001"
    read_only: true
    cap_drop: [ALL]
    security_opt:
      - no-new-privileges:true
    tmpfs:
      - /tmp
    pids_limit: 100
    mem_limit: 256m
    volumes:
      - ./server.py:/srv/server.py:ro
    ports: ["8080:8080"]
EOT