D=/home/labuser/work/day-75
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
# promtest FILE: run the burn-rate scenarios against rules FILE; $WITH_TICKET=1 also checks ErrorBudgetSlowBurn
promtest() {
python3 - "$1" "${WITH_TICKET:-0}" > "$T/slo-test.yml" <<'PY'
import sys
rules, ticket = sys.argv[1], sys.argv[2] == "1"
N = 481
def scen(name, err, at, page, tick):
    ok = e = 0.0
    a, b = [], []
    for i in range(N):
        a.append("%g" % ok); b.append("%g" % e)
        r = err(i)
        e += 1000 * r; ok += 1000 * (1 - r)
    out = ["  - interval: 1m", "    name: %s" % name, "    input_series:",
           "      - series: 'http_requests_total{job=\"api\",code=\"200\"}'", "        values: '%s'" % " ".join(a),
           "      - series: 'http_requests_total{job=\"api\",code=\"500\"}'", "        values: '%s'" % " ".join(b),
           "    promql_expr_test:"]
    def q(alert, sev, want):
        out.extend(["      - expr: count(ALERTS{alertname=\"%s\",alertstate=\"firing\",severity=\"%s\"}) or vector(0)" % (alert, sev),
                    "        eval_time: %dm" % at, "        exp_samples:", "          - value: %d" % want])
    q("ErrorBudgetBurn", "page", page)
    if ticket: q("ErrorBudgetSlowBurn", "ticket", tick)
    return "\n".join(out)
base = 0.0005
sc = [
 scen("healthy", lambda i: base, 420, 0, 0),
 scen("outage", lambda i: 0.02, 420, 1, 1),
 scen("onset", lambda i: 0.3 if i >= 300 else base, 310, 1, 0),
 scen("blip", lambda i: 0.3 if i in (300, 301) else base, 303, 0, 0),
 scen("recovered", lambda i: 0.2 if 240 <= i < 330 else base, 340, 0, 1),
 scen("below", lambda i: 0.01, 420, 0, 1),
]
print("rule_files:\n  - %s\nevaluation_interval: 1m\ntests:" % rules)
print("\n".join(sc))
PY
promtool check rules "$1" >/dev/null 2>&1 && promtool test rules "$T/slo-test.yml" >"$T/test.out" 2>&1
}
F=$D/slo-rules.yml
[ -s "$F" ] || exit 1
WITH_TICKET=1 promtest "$F"
