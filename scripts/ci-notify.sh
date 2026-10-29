#!/usr/bin/env bash
# scripts/ci-notify.sh — post a Jenkins build result to a chat webhook (Slack, Discord's /slack endpoint, or any
# generic incoming webhook that accepts {"text": ...}). Same payload shape as lib-alert.sh.
# Env: ALERT_WEBHOOK (Jenkins credential "mindforge-alert-webhook"), NOTIFY_STATUS (FAILED | UNSTABLE | RECOVERED),
#      NOTIFY_DURATION, plus Jenkins' JOB_NAME, BUILD_NUMBER, BUILD_URL, GIT_COMMIT.
# Never fails the build: a missing/unreachable webhook only logs.
set -uo pipefail

[[ -n "${ALERT_WEBHOOK:-}" ]] || { echo "ci-notify: ALERT_WEBHOOK not set, skipping"; exit 0; }

case "${NOTIFY_STATUS:-}" in
  FAILED)    icon="🔴" ;;
  UNSTABLE)  icon="🟡" ;;
  RECOVERED) icon="🟢" ;;
  *)         icon="ℹ️" ;;
esac

subject="$(git log -1 --pretty=%s 2>/dev/null || true)"
text="${icon} [mindforge] ${NOTIFY_STATUS:-DONE}: ${JOB_NAME:-build} #${BUILD_NUMBER:-?} on $(hostname) (${NOTIFY_DURATION:-?})"
[[ -z "$subject" ]] || text+=$'\n'"${GIT_COMMIT:0:7} ${subject}"
text+=$'\n'"${BUILD_URL:-}console"

# JSON-escape backslashes, quotes and newlines; "content" is Discord's field, "text" Slack's.
esc="${text//\\/\\\\}"
esc="${esc//\"/\\\"}"
esc="${esc//$'\n'/\\n}"
curl -fsS -m 10 -X POST -H 'Content-Type: application/json' \
  -d "{\"text\":\"${esc}\",\"content\":\"${esc}\"}" "$ALERT_WEBHOOK" >/dev/null \
  || echo "ci-notify: webhook post failed (build result unaffected)"
exit 0
