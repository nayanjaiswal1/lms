cat > /home/labuser/work/day-67/broken.yml <<'EOF'
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: web
    static_configs:
      - targets: ["localhost:8067"]
  - job_name: db
    static_configs:
      - targets: ["localhost:9100"]
EOF
