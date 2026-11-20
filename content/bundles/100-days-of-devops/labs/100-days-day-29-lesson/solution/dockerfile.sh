D=/home/labuser/work/day-29/harden
read -r IMG DG < $D/base-images.lock
cat > $D/Dockerfile <<EOT
FROM $IMG@$DG
RUN adduser -D -H -u 10001 app
WORKDIR /app
COPY --chown=10001:10001 app.py .
USER 10001
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/ >/dev/null || exit 1
CMD ["python", "app.py"]
EOT
printf '.env\n.git\n' > $D/.dockerignore
