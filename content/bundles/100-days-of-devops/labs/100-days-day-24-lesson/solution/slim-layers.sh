cat > /home/labuser/work/day-24/size/Dockerfile <<'EOT'
FROM alpine:3.20
RUN mkdir -p /tmp/src /opt/tool \
    && dd if=/dev/zero of=/tmp/src/tool.bin bs=1000000 count=15 2>/dev/null \
    && tar -czf /tmp/tool.tgz -C /tmp/src tool.bin \
    && tar -xzf /tmp/tool.tgz -C /opt/tool \
    && rm -rf /tmp/src /tmp/tool.tgz
EOT
