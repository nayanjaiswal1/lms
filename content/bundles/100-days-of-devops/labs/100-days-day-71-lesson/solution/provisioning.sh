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