cat > /home/labuser/work/day-23/svc/Dockerfile <<'EOT'
FROM python:3.12-alpine AS builder
WORKDIR /src
COPY . .
RUN python compile.py /out

FROM alpine:3.20
COPY --from=builder /out/app /usr/local/bin/app
EXPOSE 8080
CMD ["/usr/local/bin/app"]
EOT
