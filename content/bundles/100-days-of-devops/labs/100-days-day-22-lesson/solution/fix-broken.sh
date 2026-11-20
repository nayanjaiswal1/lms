cat > /home/labuser/work/day-22/broken/Dockerfile <<'EOT'
FROM python:3.12-alpine
RUN mkdir -p /srv && echo built > /srv/BUILD && adduser -D app
COPY app.py /srv/app.py
WORKDIR /srv
USER app
CMD ["python3", "/srv/app.py"]
EOT
