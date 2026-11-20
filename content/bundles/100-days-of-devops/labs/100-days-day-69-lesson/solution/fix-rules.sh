cat > /home/labuser/work/day-69/rules/broken.yml <<'EOF'
groups:
  - name: host
    rules:
      - alert: DiskAlmostFull
        expr: node_filesystem_avail_bytes / node_filesystem_size_bytes < 0.1
        for: 10m
        labels:
          severity: warning
      - alert: InstanceDown
        expr: up == 0
        for: 2m
        labels:
          severity: critical
      - alert: HighCPU
        expr: 1 - avg by (instance) (rate(node_cpu_seconds_total{mode="idle"}[5m])) > 0.9
        for: 15m
        labels:
          severity: warning
EOF
