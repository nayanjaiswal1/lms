cat > /home/labuser/work/day-23/stages/Dockerfile <<'EOT'
FROM python:3.12-alpine AS deps
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

FROM deps AS test
COPY . .
RUN python -m unittest discover -s tests

FROM deps AS runtime
ARG VERSION=dev
LABEL version=$VERSION
COPY app.py .
CMD ["python", "app.py"]
EOT