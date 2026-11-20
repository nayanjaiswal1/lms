#!/bin/bash
set -euo pipefail
export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-77
mkdir -p "$D/.orig"
# moto keeps all state in memory; start it once per container, detached from this shell.
if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
  setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
  for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
fi
if [ ! -e "$D/.seeded" ]; then
  mkdir -p "$D/site/css" "$D/site/js" "$D/site/img" "$D/.orig"
  printf '<!doctype html>\n<title>MindForge demo</title>\n<link rel="stylesheet" href="css/site.css">\n<h1>Hello from the bucket</h1>\n' > "$D/site/index.html"
  printf '<!doctype html>\n<title>About</title>\n<p>Static sites need no server.</p>\n' > "$D/site/about.html"
  printf '<!doctype html>\n<title>Draft</title>\n<p>Not ready to publish.</p>\n' > "$D/site/draft.html"
  printf 'body { font-family: sans-serif; margin: 2rem; }\n' > "$D/site/css/site.css"
  printf 'console.log("loaded");\n' > "$D/site/js/app.js"
  printf '<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>\n' > "$D/site/img/logo.svg"
  printf '{"release": "1", "feature_flags": {"search": false}}\n' > "$D/app.json"
  cp -a "$D/site" "$D/.orig/site"
  cp "$D/app.json" "$D/.orig/app.json"
  touch "$D/.seeded"
fi
