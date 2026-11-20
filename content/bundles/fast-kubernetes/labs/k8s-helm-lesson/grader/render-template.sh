#!/bin/bash
f=/home/labuser/work/rendered.yaml
grep -q 'kind: Deployment' "$f" && grep -q 'replicas: 2' "$f" && grep -q 'name: web-webapp' "$f"
