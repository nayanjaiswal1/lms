#!/usr/bin/env bash
# Post-deploy smoke test for a published host: what a visitor and a student actually hit.
#   bash scripts/verify-public.sh <public-host>      (kubectl context must point at the cluster)
# Fails the Jenkins build when the site is up but unusable (no content, lab pages 404, wrong redirects).
set -euo pipefail
host="${1:?usage: verify-public.sh <public-host>}"
fail=0
bad() { echo "FAIL: $*" >&2; fail=1; }
code() { curl -s -o /dev/null -m 20 -w '%{http_code}' "$@"; }

# Cloudflare and the tunnel can take a moment after a rollout.
for _ in $(seq 1 12); do [[ "$(code "https://${host}/")" == 200 ]] && break; sleep 10; done

[[ "$(code "https://${host}/")" == 200 ]]              || bad "https://${host}/ is not 200"
[[ "$(code "https://${host}/login")" == 200 ]]         || bad "/login is not 200"
[[ "$(code "https://${host}/api/auth/me")" == 401 ]]   || bad "/api/auth/me is not 401 for an anonymous visitor"
www="$(curl -s -o /dev/null -m 20 -w '%{http_code} %{redirect_url}' "https://www.${host}/" || true)"
[[ "$www" == "301 https://${host}/" ]]                  || bad "www.${host} does not 301 to the apex (got: ${www})"
# A backend that demands a captcha token needs a login page that renders the widget, else nobody can sign in by email.
gate="$(curl -s -m 20 -X POST -H 'Content-Type: application/json' -d '{}' "https://${host}/api/auth/login" || true)"
if [[ "$gate" == *"Captcha verification required"* ]]; then
  page="$(curl -s -m 20 "https://${host}/login" || true)"
  [[ "$page" == *data-sitekey=* ]] || bad "the backend requires a captcha but /login has no Turnstile widget (frontend built without TURNSTILE_SITE_KEY)"
fi
# The Google start must redirect to Google with a redirect_uri on this host (a wrong BACKEND_URL breaks sign-in).
loc="$(curl -s -o /dev/null -m 20 -w '%{redirect_url}' "https://${host}/api/auth/google" || true)"
[[ "$loc" == *"redirect_uri=https%3A%2F%2F${host}%2Fapi%2Fauth%2Fgoogle%2Fcallback"* ]] || bad "Google sign-in redirect_uri is not on ${host}"

counts="$(kubectl -n mindforge exec postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -F" " -c "SELECT (SELECT count(*) FROM courses), (SELECT count(*) FROM lab_definitions), (SELECT count(*) FROM lab_definitions WHERE published_version_id IS NULL)"')"
read -r courses labs unpublished <<<"$counts"
(( courses > 0 ))   || bad "no courses in the database (content seed did not run)"
(( labs > 0 ))      || bad "no lab definitions in the database"
(( unpublished == 0 )) || bad "${unpublished} lab definitions have no published version (labs would say 'not available yet')"

(( fail == 0 )) && echo "public smoke test passed: ${host}, ${courses} courses, ${labs} labs"
exit "$fail"
