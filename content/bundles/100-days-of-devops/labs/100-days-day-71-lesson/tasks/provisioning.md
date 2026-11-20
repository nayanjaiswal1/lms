Grafana loads datasources and dashboards at start from provisioning files. Create two files in the layout Grafana expects, using block-style YAML with two-space indents:


`/home/labuser/work/day-71/provisioning/datasources/prometheus.yml` with `apiVersion: 1` and one datasource named `Prometheus` of type `prometheus`, `uid: prom`, `url: http://localhost:9090` and `isDefault: true`.


`/home/labuser/work/day-71/provisioning/dashboards/provider.yml` with `apiVersion: 1` and one provider of `type: file` whose `options.path` is `/home/labuser/work/day-71/dashboards`.


Then put your finished `dashboard.json` into that directory as `/home/labuser/work/day-71/dashboards/api-overview.json`. The checker confirms every dashboard in that directory is valid and its panels use the datasource uid you defined.
