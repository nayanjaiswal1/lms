cat > /home/labuser/work/day-70/alertmanager.yml <<'EOF'
route:
  receiver: default
  group_by: [alertname]
  routes:
    - matchers: ['severity="critical"']
      receiver: pager
      continue: true
    - matchers: ['severity=~"warning|critical"']
      receiver: slack-all
    - matchers: ['team="database"']
      receiver: db-team
receivers:
  - name: default
  - name: pager
    webhook_configs:
      - url: http://localhost:5001/
  - name: slack-all
    webhook_configs:
      - url: http://localhost:5001/
  - name: db-team
    webhook_configs:
      - url: http://localhost:5001/
inhibit_rules:
  - source_matchers: ['severity="critical"']
    target_matchers: ['severity="warning"']
    equal: [alertname, instance]
EOF