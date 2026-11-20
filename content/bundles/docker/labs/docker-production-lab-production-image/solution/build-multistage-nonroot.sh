mkdir -p /home/labuser/work/prod && cd /home/labuser/work/prod
cat > Dockerfile <<'EOF'
FROM alpine:3.20 AS build
RUN mkdir -p /out && echo "<h1>multi-stage ok</h1>" > /out/index.html

FROM busybox:1.36
COPY --from=build /out /www
USER 1000:1000
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=2s --retries=3 CMD wget -qO- http://127.0.0.1:8080/ || exit 1
CMD ["httpd", "-f", "-p", "8080", "-h", "/www"]
EOF
docker build --network=host -t webapp:1.0 .
