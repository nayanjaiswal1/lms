D=/home/labuser/work/day-86
cat > "$D/app/Dockerfile" <<'EOT'
FROM python:3.12-slim
RUN useradd --uid 10001 --create-home app
WORKDIR /app
COPY --chown=app:app . /app
RUN pip install --no-cache-dir -r requirements.txt
USER app
EXPOSE 8000
HEALTHCHECK CMD python -c "import sys; sys.exit(0)"
CMD ["python", "main.py"]
EOT