Create a new chart named `shop` in `/home/labuser/work` with `helm create`. Write a values file `prod-values.yaml` that sets:

- `replicaCount: 3`
- the image to `nginx` with tag `1.27`
- the service port to `8080`

Install the chart as the release `shop` in namespace `d43`, using that values file (`-f`), not by editing the chart's own `values.yaml`.
