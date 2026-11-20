cat > /home/labuser/work/day-30/build/Dockerfile <<'EOT'
FROM python:3.12-alpine AS base
WORKDIR /app
COPY config/app.conf .
COPY app_src/ .
RUN python -m py_compile main.py
EXPOSE 8080
CMD ["python", "main.py"]
EOT
