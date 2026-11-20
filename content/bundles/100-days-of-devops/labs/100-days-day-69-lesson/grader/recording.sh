#!/bin/bash
D=/home/labuser/work/day-69
cd "$D" || exit 1
[ -s rules/recording.yml ] || exit 1
promtool check rules rules/recording.yml >/dev/null 2>&1 || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cat > "$T/t.yml" <<EOF
rule_files:
  - $D/rules/recording.yml
evaluation_interval: 1m
tests:
  - interval: 1m
    input_series:
      - series: 'http_requests_total{job="api",instance="a",code="200"}'
        values: '0+60x20'
      - series: 'http_requests_total{job="api",instance="b",code="500"}'
        values: '0+120x20'
      - series: 'http_requests_total{job="web",instance="c",code="200"}'
        values: '0+30x20'
    promql_expr_test:
      - expr: 'job:http_requests:rate5m'
        eval_time: 10m
        exp_samples:
          - labels: 'job:http_requests:rate5m{job="api"}'
            value: 3
          - labels: 'job:http_requests:rate5m{job="web"}'
            value: 0.5
EOF
promtool test rules "$T/t.yml" >/dev/null 2>&1
