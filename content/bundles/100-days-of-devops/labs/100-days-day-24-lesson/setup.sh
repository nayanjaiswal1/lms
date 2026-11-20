#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-24
mkdir -p "$D"
mk() { mkdir -p "$(dirname "$D/$1")"; printf '%s\n' "${2:-x}" > "$D/$1"; }
probe_df() { printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n'; }
if [ ! -e "$D/.seeded" ]; then
  for f in requirements.txt app.py src/main.py src/util.py .git/config .git/HEAD node_modules/lib/index.js node_modules/.bin/tool \
           logs/app.log logs/old.log .env .env.example README.md docs/guide.md tmp/cache.bin __pycache__/app.pyc src/__pycache__/main.pyc; do mk "ctx/$f"; done
  for f in requirements.txt src/main.py src/pkg/util.py .git/config tests/test_main.py README.md notes.txt secrets.env; do mk "ctx2/$f"; done
  probe_df > "$D/ctx/Dockerfile"
  probe_df > "$D/ctx2/Dockerfile"
  mkdir -p "$D/size"
  cat > "$D/size/Dockerfile" <<'EOT'
FROM alpine:3.20
RUN mkdir -p /tmp/src /opt/tool
RUN dd if=/dev/zero of=/tmp/src/tool.bin bs=1000000 count=15 2>/dev/null
RUN tar -czf /tmp/tool.tgz -C /tmp/src tool.bin
RUN tar -xzf /tmp/tool.tgz -C /opt/tool
RUN rm -rf /tmp/src /tmp/tool.tgz
EOT
  cat > "$D/README.txt" <<'EOT'
ctx/ and ctx2/ are build contexts whose Dockerfile copies the whole context into /ctx and lists it:
    docker build -t ctx-check ctx && docker run --rm ctx-check
size/ holds a Dockerfile whose image is much bigger than its content.
EOT
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
