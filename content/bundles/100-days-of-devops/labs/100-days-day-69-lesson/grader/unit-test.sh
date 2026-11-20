D=/home/labuser/work/day-69

cd "$D/tests" 2>/dev/null || exit 1
[ -s alerts_test.yml ] || exit 1
grep -q 'alert_rule_test' alerts_test.yml && grep -q 'exp_alerts' alerts_test.yml || exit 1
promtool test rules alerts_test.yml >/dev/null 2>&1 || exit 1
mutate() { # sed expression: the changed rule file must make the test fail
  local T; T=$(mktemp -d); mkdir "$T/rules" "$T/tests"
  cp "$D/rules/alerts.yml" "$T/rules/alerts.yml"; cp "$D/tests/alerts_test.yml" "$T/tests/"
  sed -i -E "$1" "$T/rules/alerts.yml"
  if cmp -s "$D/rules/alerts.yml" "$T/rules/alerts.yml"; then rm -rf "$T"; return 2; fi
  promtool test rules "$T/tests/alerts_test.yml" >/dev/null 2>&1; local rc=$?
  rm -rf "$T"; [ $rc -ne 0 ]
}
mutate 's/^( *for:).*/\1 30m/' || exit 1
mutate 's/0\.05/0.0000001/' || exit 1
mutate 's/severity: critical/severity: page/' || exit 1
