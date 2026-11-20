#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-21
mkdir -p "$D"
# app:1.0 is built once; which RUN step owns the biggest layer is picked at random
if ! docker image inspect app:1.0 >/dev/null 2>&1; then
  B=$(mktemp -d)
  big=$((RANDOM % 3))
  for i in 0 1 2; do
    if [ "$i" = "$big" ]; then s[$i]=$((8000000 + RANDOM * 20)); else s[$i]=$((200000 + RANDOM * 20)); fi
  done
  printf 'listen=8080\nmode=production\n' > "$B/app.conf"
  cat > "$B/Dockerfile" <<EOT
FROM busybox:1.36
COPY app.conf /opt/app/app.conf
RUN head -c ${s[0]} /dev/zero | tr '\0' a > /opt/app/cache.dat
ENV APP_ENV=production
RUN head -c ${s[1]} /dev/zero | tr '\0' b > /opt/app/assets.dat
EXPOSE 8080
RUN head -c ${s[2]} /dev/zero | tr '\0' c > /opt/app/data.dat
CMD ["sh", "-c", "echo app 1.0; sleep 3600"]
EOT
  docker build -q -t app:1.0 "$B" >/dev/null
  rm -rf "$B"
fi
echo "The image app:1.0 is in this lab's Docker daemon. Inspect it with docker image inspect and docker history." > "$D/README.txt"
chown -R labuser:labuser "$D"
