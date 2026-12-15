#!/usr/bin/env bash
# scripts/ci-notify.sh — email a Jenkins build result through the app's own SMTP account.
# Credentials: SMTP_USER/SMTP_PASS come from k8s/secrets.<DEPLOY_ENV>.env (the "mindforge-secrets-env" credential, installed
# by the Prepare stage); SMTP_HOST/SMTP_PORT/EMAIL_FROM from the deployed mindforge-config ConfigMap. Nothing new to configure.
# Env: ALERT_EMAIL (recipient), NOTIFY_STATUS (FAILED | UNSTABLE | RECOVERED), NOTIFY_DURATION, DEPLOY_ENV, plus Jenkins'
# JOB_NAME, BUILD_NUMBER, BUILD_URL, GIT_COMMIT.
# Never fails the build: any missing piece only logs and exits 0.
set -uo pipefail

skip() { echo "ci-notify: $* — skipping"; exit 0; }

secrets="k8s/secrets.${DEPLOY_ENV:-}.env"
[[ -f "$secrets" ]] || skip "$secrets not found"
# grep, never `source`: values may contain characters the shell would interpret.
secret() { grep -m1 "^$1=" "$secrets" | cut -d= -f2-; }
ALERT_EMAIL="${ALERT_EMAIL:-$(secret ALERT_EMAIL)}"   # personal address lives in the secrets file, not in git
[[ -n "$ALERT_EMAIL" ]] || skip "ALERT_EMAIL is empty"
cfg() { ${KUBECTL:-kubectl} get configmap mindforge-config -n mindforge -o "jsonpath={.data.$1}" 2>/dev/null; }

user="$(secret SMTP_USER)"; pass="$(secret SMTP_PASS)"
host="$(cfg SMTP_HOST)"; port="$(cfg SMTP_PORT)"; from="$(secret EMAIL_FROM)"; [[ -n "$from" ]] || from="$(cfg EMAIL_FROM)"
[[ -n "$user" && -n "$pass" && -n "$host" && -n "$from" ]] || skip "SMTP settings unavailable (no deployed config yet?)"
port="${port:-587}"
scheme=smtp; [[ "$port" == 465 ]] && scheme=smtps   # 465 = implicit TLS; otherwise STARTTLS is required below

subject="$(git log -1 --pretty=%s 2>/dev/null || true)"
msg="$(mktemp)"; trap 'rm -f "$msg"' EXIT
{
  echo "From: MindForge CI <${from}>"
  echo "To: ${ALERT_EMAIL}"
  echo "Subject: [mindforge] ${NOTIFY_STATUS:-DONE}: ${JOB_NAME:-build} #${BUILD_NUMBER:-?}"
  echo "Date: $(date -R)"
  echo "Content-Type: text/plain; charset=utf-8"
  echo
  echo "Build:    ${JOB_NAME:-build} #${BUILD_NUMBER:-?} — ${NOTIFY_STATUS:-DONE}"
  echo "Host:     $(hostname)"
  echo "Duration: ${NOTIFY_DURATION:-?}"
  [[ -z "$subject" ]] || echo "Commit:   ${GIT_COMMIT:0:7} ${subject}"
  [[ -z "${BUILD_URL:-}" ]] || echo "Console:  ${BUILD_URL}console"
} | sed 's/$/\r/' > "$msg"

curl -fsS -m 30 --ssl-reqd --url "${scheme}://${host}:${port}" \
  --user "${user}:${pass}" --mail-from "$from" --mail-rcpt "$ALERT_EMAIL" -T "$msg" >/dev/null \
  || echo "ci-notify: email send failed (build result unaffected)"
exit 0
