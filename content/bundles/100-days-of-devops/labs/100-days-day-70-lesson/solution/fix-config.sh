cat > /home/labuser/work/day-70/broken.yml <<'EOF'
route:
  receiver: ops
  group_by: [alertname]
  group_wait: 30s
  routes:
    - match:
        severity: critical
      receiver: oncall
    - matchers:
        - team = "payments"
      receiver: payments-team
receivers:
  - name: ops
  - name: oncall
    webhook_configs:
      - url: http://localhost:5001/
  - name: payments-team
    webhook_configs:
      - url: http://localhost:5001/
EOF
