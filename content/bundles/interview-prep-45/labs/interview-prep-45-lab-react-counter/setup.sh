#!/bin/bash
# The image's app-runner starts .lab/start.sh (written above) as labuser;
# this probe just confirms readiness — the platform retries it.
curl -sf --max-time 2 http://localhost:5173/ >/dev/null
