---
kind: lesson
id_key: 100-days/day-71/lesson
course: 100-days-of-devops
section: day-71-grafana-dashboards-as-code
section_title: "Day 71: Grafana dashboards as code"
section_position: 85
title: "Day 71: Dashboard JSON, validation and provisioning"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-71
    mkdir -p "$D/.orig" "$D/dashboards"
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/.orig/data" "$D/data"
      # Same saved hour of API metrics as day 68 (June 1 2025, 12:00-13:00 UTC), built into a TSDB.
      awk -v base=1748779200 'BEGIN{
       print "# TYPE http_requests counter"
       split("a:8080 b:8080", ins, " ")
       for (i=0;i<=240;i++) { ts=base+i*15
        for (k=1;k<=2;k++) { inst=ins[k]
         if (k==1) { c200=(i<=120)?148*i:148*120+78*(i-120); c500=2*i }
         else      { c200=(i<=120)?298*i:298*120+270*(i-120); c500=(i<=120)?2*i:2*120+30*(i-120) }
         printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"200\"} %d %d\n", inst, c200, ts
         printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"500\"} %d %d\n", inst, c500, ts } }
       print "# TYPE http_request_duration_seconds histogram"
       n=split("0.05 0.1 0.25 0.5 1 +Inf", le, " ")
       split("60 105 135 147 150 150", sa, " ")
       split("120 210 270 294 300 300", sb, " ")
       split("30 90 180 240 285 300", sc, " ")
       for (i=0;i<=240;i++) { ts=base+i*15
        for (k=1;k<=2;k++) { inst=ins[k]
         for (j=1;j<=n;j++) {
          if (k==1) v=sa[j]*i; else if (i<=120) v=sb[j]*i; else v=sb[j]*120+sc[j]*(i-120)
          printf "http_request_duration_seconds_bucket{job=\"api\",instance=\"%s\",le=\"%s\"} %d %d\n", inst, le[j], v, ts }
         tot=(k==1)?150*i:300*i
         printf "http_request_duration_seconds_count{job=\"api\",instance=\"%s\"} %d %d\n", inst, tot, ts
         printf "http_request_duration_seconds_sum{job=\"api\",instance=\"%s\"} %.2f %d\n", inst, tot*0.12, ts } }
       print "# EOF" }' > "$D/.orig/series.om"
      promtool tsdb create-blocks-from openmetrics "$D/.orig/series.om" "$D/.orig/data" >/dev/null
      cat > "$D/broken-dashboard.json" <<'JSON'
    {
      "title": "Checkout health",
      "schemaVersion": "39",
      "panels": [
        {"id": 1, "type": "timeseries", "title": "Request rate",
         "datasource": {"type": "prometheus", "uid": "prom"},
         "gridPos": {"h": 8, "w": 12, "x": 0, "y": 0},
         "targets": [{"refId": "A", "expr": "sum(rate(http_requests_total[5m]))"}]},
        {"id": 2, "type": "timeseries", "title": "Error rate",
         "datasource": {"type": "prometheus", "uid": "prom"},
         "gridPos": {"h": 8, "w": 12, "x": 12, "y": 0},
         "targets": [{"refId": "A", "expr": "sum(rate(http_requests_total{code=\"500\"}[5m])"}]},
        {"id": 2, "type": "timeseries", "title": "p95 latency",
         "datasource": {"type": "prometheus", "uid": "prom"},
         "gridPos": {"h": 8, "w": 12, "x": 0, "y": 8},
         "targets": [{"refId": "A", "expr": "histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))"}]},
        {"id": 4, "type": "stat", "title": "Instances up",
         "datasource": {"type": "prometheus", "uid": "prom"},
         "gridPos": {"h": 8, "w": 12, "x": 6, "y": 8},
         "targets": [{"refId": "A", "expr": "count(count by (instance) (http_requests_total))"}]}
      ]
    }
    JSON
      cp "$D/broken-dashboard.json" "$D/.orig/broken-dashboard.json"
      touch "$D/.seeded"
    fi
    printf 'global:\n' > "$D/prometheus.yml"
    cat > "$D/start-prom.sh" <<'SH'
    #!/bin/bash
    # Prometheus on the saved hour of data. Long retention keeps the old samples.
    cd /home/labuser/work/day-71
    exec prometheus --config.file=prometheus.yml --storage.tsdb.path=data \
      --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:9090
    SH
    chmod +x "$D/start-prom.sh"
  tasks:
  - id_key: write-dashboard
    title: Write a dashboard as JSON
    points: 25
    is_stateful: true
    description: |
      The lab has no Grafana, but a Grafana dashboard is only a JSON document, so you can write and test it like any other config file. Create `/home/labuser/work/day-71/dashboard.json` with `uid` `api-overview`, a `title`, `schemaVersion` 39 and at least three panels with unique ids that sit inside the 24-column grid without overlapping. Every panel uses the datasource `{"type": "prometheus", "uid": "prom"}`. Among the panels there must be one showing the total request rate, `sum(rate(http_requests_total[5m]))`, and one showing the 95th percentile latency from `http_request_duration_seconds_bucket`. The saved dataset is in `/home/labuser/work/day-71/data` (start it with `./start-prom.sh > prom.log 2>&1 &` to try your queries). Use fixed windows such as `[5m]` and no Grafana variables (`$__rate_interval`), since there is nothing here to expand them.


      The checker runs every panel query against a private Prometheus and requires real data from each of them.
    verification_script: |
      D=/home/labuser/work/day-71
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      cat > "$T/check.jq" <<'JQ'
      def ov(a;b): a.x < b.x+b.w and b.x < a.x+a.w and a.y < b.y+b.h and b.y < a.y+a.h;
      (.uid|type=="string" and length>0) and (.title|type=="string" and length>0)
      and (.schemaVersion|type=="number") and (.panels|type=="array" and length>0)
      and ([.panels[].id]|all(type=="number"))
      and ([.panels[].id]|length==(unique|length))
      and all(.panels[]; (.targets|type=="array" and length>0 and all(.[]; .expr|type=="string" and length>0))
          and (.gridPos|type=="object") and (.gridPos.w>0) and (.gridPos.h>0) and (.gridPos.x>=0) and (.gridPos.x+.gridPos.w<=24)
          and (.datasource.uid|type=="string" and length>0))
      and ((.panels|length) as $n | [range(0;$n) as $i | range($i+1;$n) as $j | ov(.panels[$i].gridPos; .panels[$j].gridPos)] | any | not)
      JQ
      valid() { jq -e -f "$T/check.jq" "$1" >/dev/null 2>&1; }
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19071 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19071/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or "ERR"
        curl -s -m 5 http://127.0.0.1:19071/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      F=$D/dashboard.json
      [ -s "$F" ] || exit 1
      valid "$F" || exit 1
      jq -e '.uid=="api-overview" and (.panels|length)>=3' "$F" >/dev/null || exit 1
      exprs=$(jq -r '.panels[].targets[].expr' "$F")
      grep -q '\$' <<<"$exprs" && exit 1
      RATE='sum(rate(http_requests_total[5m]))'
      P95='histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))'
      for t in 1748780400 1748782200; do
        found_rate= ; found_p95=
        want_rate=$(ev "$RATE" $t); want_p95=$(ev "$P95" $t)
        while IFS= read -r e; do
          got=$(ev "$e" $t)
          [ "$got" != '"ERR"' ] && [ "$got" != "[]" ] || exit 1
          [ "$got" = "$want_rate" ] && found_rate=1
          [ "$got" = "$want_p95" ] && found_p95=1
        done <<<"$exprs"
        [ -n "$found_rate" ] && [ -n "$found_p95" ] || exit 1
      done
    hint_context: |
      Hint 1: The top level needs `uid`, `title`, `schemaVersion` (a number) and `panels` (an array). Each panel needs `id`, `type`, `title`, `datasource`, `gridPos` and `targets`.
      Hint 2: `gridPos` is `{"h": 8, "w": 12, "x": 0, "y": 0}` on a grid 24 columns wide. Two panels side by side use `x` 0 and 12 with `w` 12; the next row starts at `y` 8. Each target is `{"refId": "A", "expr": "..."}`.
      Hint 3: Write it with a heredoc (`cat > dashboard.json <<'JSON'`), then check it with `jq . dashboard.json`. For the third panel use `histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))`.
    explanation_context: |
      A dashboard is data: the Grafana UI reads and writes exactly this JSON. Keeping it in a repository gives you review, history and rollback, and lets a pipeline reject a broken one before it reaches the server. The `uid` is the stable identity (links and provisioning use it, not the title), panel `id`s must be unique inside the dashboard, and `gridPos` places a panel on a 24 column grid. The check does not just look at the shape: it runs every query against a Prometheus holding the saved data, so a panel that points at a metric that does not exist is caught.
    solution_script: |
      cat > /home/labuser/work/day-71/dashboard.json <<'JSON'
      {
        "uid": "api-overview",
        "title": "API overview",
        "schemaVersion": 39,
        "refresh": "30s",
        "panels": [
          {"id": 1, "type": "timeseries", "title": "Request rate",
           "datasource": {"type": "prometheus", "uid": "prom"},
           "gridPos": {"h": 8, "w": 12, "x": 0, "y": 0},
           "targets": [{"refId": "A", "expr": "sum(rate(http_requests_total[5m]))"}]},
          {"id": 2, "type": "timeseries", "title": "Errors per instance",
           "datasource": {"type": "prometheus", "uid": "prom"},
           "gridPos": {"h": 8, "w": 12, "x": 12, "y": 0},
           "targets": [{"refId": "A", "expr": "sum by (instance) (rate(http_requests_total{code=\"500\"}[5m]))"}]},
          {"id": 3, "type": "timeseries", "title": "p95 latency",
           "datasource": {"type": "prometheus", "uid": "prom"},
           "gridPos": {"h": 8, "w": 24, "x": 0, "y": 8},
           "targets": [{"refId": "A", "expr": "histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))"}]}
        ]
      }
      JSON
  - id_key: fix-dashboard
    title: Repair a broken dashboard
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-71/broken-dashboard.json` was exported by someone in a hurry and has four defects: it has no `uid`, its `schemaVersion` is a string, two panels share an id, and the "Instances up" panel overlaps the "p95 latency" panel. One query also has an unbalanced parenthesis. Fix the file in place without removing any panel or replacing a query with a constant: the four panel titles stay, and the "Error rate" panel keeps measuring `500` responses.
    verification_script: |
      D=/home/labuser/work/day-71
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      cat > "$T/check.jq" <<'JQ'
      def ov(a;b): a.x < b.x+b.w and b.x < a.x+a.w and a.y < b.y+b.h and b.y < a.y+a.h;
      (.uid|type=="string" and length>0) and (.title|type=="string" and length>0)
      and (.schemaVersion|type=="number") and (.panels|type=="array" and length>0)
      and ([.panels[].id]|all(type=="number"))
      and ([.panels[].id]|length==(unique|length))
      and all(.panels[]; (.targets|type=="array" and length>0 and all(.[]; .expr|type=="string" and length>0))
          and (.gridPos|type=="object") and (.gridPos.w>0) and (.gridPos.h>0) and (.gridPos.x>=0) and (.gridPos.x+.gridPos.w<=24)
          and (.datasource.uid|type=="string" and length>0))
      and ((.panels|length) as $n | [range(0;$n) as $i | range($i+1;$n) as $j | ov(.panels[$i].gridPos; .panels[$j].gridPos)] | any | not)
      JQ
      valid() { jq -e -f "$T/check.jq" "$1" >/dev/null 2>&1; }
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19071 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19071/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or "ERR"
        curl -s -m 5 http://127.0.0.1:19071/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      F=$D/broken-dashboard.json
      [ -s "$F" ] || exit 1
      valid "$F" || exit 1
      # The same four panels must survive (nothing deleted to make the file valid).
      [ "$(jq -c '[.panels[].title]|sort' "$F")" = "$(jq -c '[.panels[].title]|sort' "$D/.orig/broken-dashboard.json")" ] || exit 1
      [ "$(jq -c '[.panels[].targets[].expr]|length' "$F")" = 4 ] || exit 1
      while IFS= read -r e; do
        [ "$(ev "$e" 1748780400)" != '"ERR"' ] || exit 1
      done < <(jq -r '.panels[].targets[].expr' "$F")
      # The repaired error panel still measures 500s, and the original queries were not replaced by constants.
      jq -e '[.panels[] | select(.title=="Error rate") | .targets[0].expr | test("500") and test("rate\\(")] | all' "$F" >/dev/null
    hint_context: |
      Hint 1: `jq . broken-dashboard.json` shows the structure. Look at each panel's `id` and `gridPos`, then at the keys at the top.
      Hint 2: To see which query is invalid, send each `expr` to a running Prometheus (`./start-prom.sh > prom.log 2>&1 &`, then `curl -s localhost:9090/api/v1/query --data-urlencode 'query=...'`) and read the `error` field.
      Hint 3: Give the dashboard a `uid`, make `schemaVersion` the number 39, change the second `"id": 2` to 3, move the last panel to `"x": 12, "y": 8` (beside the p95 panel), and close the parenthesis in the "Error rate" query.
    explanation_context: |
      Most dashboard breakage is structural, not visual: a missing `uid` makes provisioning generate a random one, duplicate panel ids make the UI mix up edits, and overlapping `gridPos` values push panels around. A bad query only shows as "No data" in the browser, so testing the expressions against the data source catches it earlier. The check also requires that you kept all four panels and the 500-rate query, so deleting the problem is not a fix.
    solution_script: |
      cd /home/labuser/work/day-71
      jq '.uid="checkout-health" | .schemaVersion=39
        | (.panels[1].targets[0].expr) = "sum(rate(http_requests_total{code=\"500\"}[5m]))"
        | (.panels[2].id) = 3
        | (.panels[3].gridPos) = {"h":8,"w":12,"x":12,"y":8}' .orig/broken-dashboard.json > broken-dashboard.json
  - id_key: validate-script
    title: Write a dashboard validator
    points: 25
    is_stateful: true
    description: |
      Write an executable script `/home/labuser/work/day-71/validate.sh` that takes a dashboard file as its first argument and exits 0 only if the dashboard is valid by these four rules: it has a non-empty string `uid`; panel ids are unique; every panel has at least one target and every target has a non-empty `expr`; no panel runs past the right edge (`x + w` is at most 24). It exits non-zero for anything else, including a file that is not JSON, and prints nothing needed. The checker runs your script on a valid dashboard and on eight broken ones.
    verification_script: |
      D=/home/labuser/work/day-71
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      V=$D/validate.sh
      [ -s "$V" ] || exit 1
      cat > "$T/good.json" <<'JSON'
      {"uid":"u1","title":"T","schemaVersion":39,"panels":[
       {"id":1,"type":"stat","title":"a","datasource":{"uid":"prom"},"gridPos":{"h":4,"w":12,"x":0,"y":0},"targets":[{"expr":"up"}]},
       {"id":2,"type":"stat","title":"b","datasource":{"uid":"prom"},"gridPos":{"h":4,"w":12,"x":12,"y":0},"targets":[{"expr":"up"},{"expr":"count(up)"}]}]}
      JSON
      run() { timeout 10 bash "$V" "$1" >/dev/null 2>&1 </dev/null; }
      run "$T/good.json" || exit 1
      jq 'del(.uid)' "$T/good.json" > "$T/c1.json"
      jq '.uid=""' "$T/good.json" > "$T/c2.json"
      jq '.panels[1].id=1' "$T/good.json" > "$T/c3.json"
      jq '.panels[1].targets[1].expr=""' "$T/good.json" > "$T/c4.json"
      jq 'del(.panels[0].targets[0].expr)' "$T/good.json" > "$T/c5.json"
      jq '.panels[1].gridPos.x=18' "$T/good.json" > "$T/c6.json"
      jq '.panels[0].targets=[]' "$T/good.json" > "$T/c7.json"
      echo '{"uid":"u1",' > "$T/c8.json"
      for i in 1 2 3 4 5 6 7 8; do run "$T/c$i.json" && exit 1; done
      # a different valid dashboard must still pass (no hard-coded file name or uid)
      jq '.uid="other" | .panels[0].id=7 | .panels[1].id=9 | .panels[1].gridPos.x=0 | .panels[1].gridPos.y=4' "$T/good.json" > "$T/g2.json"
      run "$T/g2.json" || exit 1
      exit 0
    hint_context: |
      Hint 1: `jq -e 'EXPRESSION' file` exits 0 when the last output is neither `false` nor `null`, and non-zero otherwise, including when the input is not valid JSON.
      Hint 2: Unique ids: `[.panels[].id] | length == (unique | length)`. Edge check: `all(.panels[]; .gridPos.x + .gridPos.w <= 24)`. Combine the rules with `and`.
      Hint 3: Use `all(.panels[]; (.targets | length > 0) and all(.targets[]; (.expr | type == "string" and length > 0)))` for targets. Remember `chmod +x validate.sh` and `"$1"` for the file argument.
    explanation_context: |
      A validator that runs in CI is the cheapest way to keep dashboards honest: it fails the pull request instead of a human noticing a blank panel during an incident. Every rule here is a real way to break a dashboard. The checker feeds your script eight different broken files, so a validator that only checks one rule (for example only the `uid`) or always returns success is caught, and a valid file with different ids and a different uid still has to pass.
    solution_script: |
      cat > /home/labuser/work/day-71/validate.sh <<'SH'
      #!/bin/bash
      # usage: validate.sh dashboard.json  (exit 0 = valid)
      jq -e '
        (.uid|type=="string" and length>0)
        and ([.panels[].id]|length==(unique|length))
        and all(.panels[]; (.targets|type=="array" and length>0) and all(.targets[]; .expr|type=="string" and length>0))
        and all(.panels[]; .gridPos.x + .gridPos.w <= 24)
      ' "$1" >/dev/null 2>&1
      SH
      chmod +x /home/labuser/work/day-71/validate.sh
  - id_key: provisioning
    title: Provision the datasource and dashboards
    points: 25
    is_stateful: true
    description: |
      Grafana loads datasources and dashboards at start from provisioning files. Create two files in the layout Grafana expects, using block-style YAML with two-space indents:


      `/home/labuser/work/day-71/provisioning/datasources/prometheus.yml` with `apiVersion: 1` and one datasource named `Prometheus` of type `prometheus`, `uid: prom`, `url: http://localhost:9090` and `isDefault: true`.


      `/home/labuser/work/day-71/provisioning/dashboards/provider.yml` with `apiVersion: 1` and one provider of `type: file` whose `options.path` is `/home/labuser/work/day-71/dashboards`.


      Then put your finished `dashboard.json` into that directory as `/home/labuser/work/day-71/dashboards/api-overview.json`. The checker confirms every dashboard in that directory is valid and its panels use the datasource uid you defined.
    verification_script: |
      D=/home/labuser/work/day-71
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      cat > "$T/check.jq" <<'JQ'
      def ov(a;b): a.x < b.x+b.w and b.x < a.x+a.w and a.y < b.y+b.h and b.y < a.y+a.h;
      (.uid|type=="string" and length>0) and (.title|type=="string" and length>0)
      and (.schemaVersion|type=="number") and (.panels|type=="array" and length>0)
      and ([.panels[].id]|all(type=="number"))
      and ([.panels[].id]|length==(unique|length))
      and all(.panels[]; (.targets|type=="array" and length>0 and all(.[]; .expr|type=="string" and length>0))
          and (.gridPos|type=="object") and (.gridPos.w>0) and (.gridPos.h>0) and (.gridPos.x>=0) and (.gridPos.x+.gridPos.w<=24)
          and (.datasource.uid|type=="string" and length>0))
      and ((.panels|length) as $n | [range(0;$n) as $i | range($i+1;$n) as $j | ov(.panels[$i].gridPos; .panels[$j].gridPos)] | any | not)
      JQ
      valid() { jq -e -f "$T/check.jq" "$1" >/dev/null 2>&1; }
      P=$D/provisioning
      DS=$P/datasources/prometheus.yml
      PR=$P/dashboards/provider.yml
      [ -s "$DS" ] && [ -s "$PR" ] || exit 1
      # YAML parsers are not available in the lab, so the layout is checked line by line (block style, 2-space indents).
      grep -qE '^apiVersion: 1$' "$DS" && grep -qE '^datasources:$' "$DS" || exit 1
      grep -qE '^  - name: Prometheus$' "$DS" && grep -qE '^    type: prometheus$' "$DS" || exit 1
      grep -qE '^    url: http://localhost:9090/?$' "$DS" && grep -qE '^    isDefault: true$' "$DS" || exit 1
      uid=$(sed -n 's/^    uid: *\([A-Za-z0-9_-]*\) *$/\1/p' "$DS")
      [ -n "$uid" ] || exit 1
      grep -qE '^apiVersion: 1$' "$PR" && grep -qE '^providers:$' "$PR" || exit 1
      grep -qE '^    type: file$' "$PR" || exit 1
      path=$(sed -n 's/^      path: *\(.*[^ ]\) *$/\1/p' "$PR")
      [ "$path" = "$D/dashboards" ] || exit 1
      # The dashboard directory the provider points at must hold at least one valid dashboard that uses the datasource uid.
      n=0
      for f in "$D"/dashboards/*.json; do
        [ -f "$f" ] || continue
        valid "$f" || exit 1
        jq -e --arg u "$uid" '[.panels[].datasource.uid] | all(. == $u)' "$f" >/dev/null || exit 1
        n=$((n+1))
      done
      [ "$n" -ge 1 ]
    hint_context: |
      Hint 1: Datasource file: top-level `apiVersion: 1` and `datasources:`, then a list item (`  - name: Prometheus`) with `type`, `uid`, `access`, `url` and `isDefault` indented four spaces under it.
      Hint 2: Provider file: `apiVersion: 1`, `providers:`, a list item `  - name: default` with `type: file` and an `options:` map containing `path:`.
      Hint 3: The panels in `dashboard.json` already use uid `prom`, so name the datasource uid `prom` and copy the file: `mkdir -p dashboards && cp dashboard.json dashboards/api-overview.json`.
    explanation_context: |
      Provisioning makes a Grafana instance reproducible: datasources come from `provisioning/datasources/*.yml` and dashboards from a provider that watches a directory. The datasource `uid` is the glue, because dashboards refer to it, not to the name; a mismatch gives panels that load but show "datasource not found". The same directory structure works unchanged in a container image or a Helm chart, which is why keeping dashboards as files beats clicking them together by hand.
    solution_script: |
      D=/home/labuser/work/day-71
      mkdir -p "$D/provisioning/datasources" "$D/provisioning/dashboards" "$D/dashboards"
      cat > "$D/provisioning/datasources/prometheus.yml" <<YAML
      apiVersion: 1
      datasources:
        - name: Prometheus
          type: prometheus
          uid: prom
          access: proxy
          url: http://localhost:9090
          isDefault: true
      YAML
      cat > "$D/provisioning/dashboards/provider.yml" <<YAML
      apiVersion: 1
      providers:
        - name: default
          type: file
          options:
            path: $D/dashboards
      YAML
      cp "$D/dashboard.json" "$D/dashboards/api-overview.json"
---

A dashboard that exists only in a web UI has no history, no review and no way back. Grafana stores dashboards as JSON and loads datasources and dashboards from files at start, so the whole thing can live in git. There is no Grafana in this lab; you will write and test the same JSON and YAML, and check the queries against a real Prometheus.

## A dashboard is a JSON document

The top level holds `uid` (stable identity, used in URLs and provisioning), `title`, `schemaVersion` (the format version Grafana migrates from) and `panels`. A panel has a unique `id`, a `type` (`timeseries`, `stat`, `table`), a `title`, a `datasource`, a `gridPos` and `targets`. Each target carries the query in `expr`.

```json
{"uid": "api-overview", "title": "API overview", "schemaVersion": 39,
 "panels": [
  {"id": 1, "type": "timeseries", "title": "Request rate",
   "datasource": {"type": "prometheus", "uid": "prom"},
   "gridPos": {"h": 8, "w": 12, "x": 0, "y": 0},
   "targets": [{"refId": "A", "expr": "sum(rate(http_requests_total[5m]))"}]}]}
```

The grid is 24 columns wide and each unit of height is a row of about 30 pixels. `x` and `w` are columns, `y` and `h` are rows. Panels that overlap are pushed down by the UI, which is rarely what the author meant. Grafana expands variables such as `$__rate_interval` at render time; in this lab use fixed windows because nothing expands them.

[[lab-task:1]]

## Finding and fixing structural problems

Dashboards exported from a UI and edited by hand accumulate defects: missing uids, duplicate ids after a copy and paste, panels sitting on top of each other, queries with a typo. `jq` is the right tool to inspect them (`jq '.panels[] | {id, title, gridPos}'`), and a running Prometheus is the right tool to test an expression: the HTTP API returns an `error` field for a bad one.

[[lab-task:2]]

## A validator for the pipeline

Write the rules down once and run them on every change. A few lines of `jq` with `-e` is enough: `-e` makes the exit code follow the result, so `jq -e 'EXPRESSION' file && echo valid` works in a shell or a CI job. A good validator tests many different mistakes, not just the one that happened last week.

[[lab-task:3]]

## Provisioning

Grafana reads `provisioning/datasources/*.yml` and `provisioning/dashboards/*.yml` at start. A datasource file lists connections (name, type, `uid`, `url`, `isDefault`). A dashboard provider names a folder to watch (`type: file`, `options.path`), and every JSON file in it becomes a dashboard. Because dashboards refer to the datasource `uid`, rename one without the other and every panel breaks.

```yaml
apiVersion: 1
datasources:
  - name: Prometheus
    type: prometheus
    uid: prom
    url: http://prometheus:9090
```

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d71-q1", "type": "mcq",
    "prompt": "A teammate renames the Prometheus datasource in the provisioning file but leaves its uid alone. What happens to the dashboards?",
    "options": [
      {"id": "a", "text": "They keep working, because panels refer to the datasource by uid"},
      {"id": "b", "text": "Every panel shows an error because the name changed"},
      {"id": "c", "text": "Grafana deletes the dashboards"},
      {"id": "d", "text": "Only panels in the first row are affected"}
    ],
    "correct": "a",
    "explanation": "Dashboards reference the datasource uid, which stays the same. Changing the uid is what breaks every panel." },
  { "id": "d71-q2", "type": "mcq",
    "prompt": "Why does a CI job that runs a dashboard validator help more than reviewing the JSON by eye?",
    "options": [
      {"id": "a", "text": "It catches duplicate ids, missing uids and empty queries that are easy to miss in a large diff"},
      {"id": "b", "text": "It makes the dashboards load faster"},
      {"id": "c", "text": "It removes the need for a Prometheus server"},
      {"id": "d", "text": "It converts the dashboards to YAML"}
    ],
    "correct": "a",
    "explanation": "Mechanical rules are checked the same way every time; reviewers are better spent on what the panels should show." }
] }
```
