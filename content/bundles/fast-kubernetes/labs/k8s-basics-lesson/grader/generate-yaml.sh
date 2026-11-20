#!/bin/bash
f=/home/labuser/work/web.yaml
test -f "$f" && grep -q 'kind: Pod' "$f" && grep -q 'name: web' "$f" && ! kubectl get pod web >/dev/null 2>&1
