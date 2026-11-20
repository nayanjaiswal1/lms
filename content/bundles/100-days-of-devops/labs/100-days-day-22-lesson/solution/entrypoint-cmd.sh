cat > /home/labuser/work/day-22/cli/Dockerfile <<'EOT'
FROM alpine:3.20
COPY run.sh /usr/local/bin/run.sh
ENTRYPOINT ["/usr/local/bin/run.sh"]
CMD ["--port", "8080"]
EOT