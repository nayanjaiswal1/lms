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
