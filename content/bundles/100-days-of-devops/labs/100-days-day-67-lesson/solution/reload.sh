cd /home/labuser/work/day-67
setsid node_exporter --web.listen-address=127.0.0.1:9100 >node.log 2>&1 </dev/null &
cat > prometheus.yml <<'EOF'
global:
  scrape_interval: 5s
scrape_configs:
  - job_name: prometheus
    static_configs:
      - targets: ["localhost:9090"]
  - job_name: app
    static_configs:
      - targets: ["localhost:8067"]
        labels:
          env: lab
  - job_name: node
    static_configs:
      - targets: ["localhost:9100"]
EOF
promtool check config prometheus.yml >/dev/null
sleep 3
kill -HUP "$(pgrep -x prometheus | head -n1)"