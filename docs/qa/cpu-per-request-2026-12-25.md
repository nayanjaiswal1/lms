Requests per endpoint: 100, one at a time. Host: 7.0.0-44-generic, 4 CPUs. Pods under 0.01 ms per request are left out.

## frontend /healthz

| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |
|---|---|---|---|---|
| mindforge/frontend-7dc85cf5d7-5bdzf | 7.26 | 10116714 | 16562994 | 0.61 |
| monitoring/prometheus-kps-kube-prometheus-stack-prometheus-0 | 0.65 | 1702894 | 1438968 | 1.18 |
| mindforge/postgres-0 | 0.47 | 524623 | 928577 | 0.56 |
| mindforge/redis-bcbfc9c88-khfrf | 0.26 | 377291 | 565189 | 0.67 |
| mindforge/backend-687b4dd9db-ghjxz | 0.13 | 56562 | 170472 | 0.33 |
| monitoring/kps-grafana-6b849b57bd-65x9v | 0.08 | 38964 | 129883 | 0.30 |
| fms/redis-6b964c4446-vvltv | 0.04 | 91860 | 90147 | 1.02 |

## frontend /

| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |
|---|---|---|---|---|
| mindforge/frontend-7dc85cf5d7-5bdzf | 69.89 | 132081670 | 159806614 | 0.83 |
| mindforge/postgres-0 | 3.33 | 6420901 | 7263880 | 0.88 |
| mindforge/backend-687b4dd9db-ghjxz | 1.17 | 707116 | 2081727 | 0.34 |
| monitoring/kps-grafana-6b849b57bd-65x9v | 1.11 | 1536090 | 2126616 | 0.72 |
| monitoring/prometheus-kps-kube-prometheus-stack-prometheus-0 | 0.79 | 1313319 | 1673941 | 0.78 |
| mindforge/redis-bcbfc9c88-khfrf | 0.64 | 1194345 | 1367589 | 0.87 |
| fms/redis-6b964c4446-vvltv | 0.42 | 893904 | 861689 | 1.04 |
| monitoring/kps-kube-prometheus-stack-operator-85bd65598-rqw54 | 0.13 | 98200 | 224167 | 0.44 |
| fms/backend-7bfdddbbbd-gmwq6 | 0.08 | 41080 | 164627 | 0.25 |
| mindforge/minio-0 | 0.03 | 19509 | 53941 | 0.36 |
| mindforge/labproxy-6584d89cd4-pxql9 | 0.01 | 8834 | 28524 | 0.31 |

## backend /health

| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |
|---|---|---|---|---|
| mindforge/backend-687b4dd9db-ghjxz | 0.80 | 320577 | 876530 | 0.37 |
| mindforge/postgres-0 | 0.19 | 22605 | 57820 | 0.39 |
| mindforge/redis-bcbfc9c88-khfrf | 0.06 | 37527 | 39691 | 0.95 |
| monitoring/kps-grafana-6b849b57bd-65x9v | 0.05 | 10380 | 32099 | 0.32 |
| fms/redis-6b964c4446-vvltv | 0.05 | 18311 | 20350 | 0.90 |
| monitoring/prometheus-kps-kube-prometheus-stack-prometheus-0 | 0.01 | 3256 | 9618 | 0.34 |

## backend /api/public/courses

| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |
|---|---|---|---|---|
| mindforge/postgres-0 | 2.71 | 2452028 | 3285622 | 0.75 |
| mindforge/backend-687b4dd9db-ghjxz | 1.51 | 1455270 | 2966156 | 0.49 |
| mindforge/redis-bcbfc9c88-khfrf | 0.25 | 222840 | 536337 | 0.42 |
| monitoring/prometheus-kps-kube-prometheus-stack-prometheus-0 | 0.12 | 19980 | 55594 | 0.36 |
| monitoring/kps-grafana-6b849b57bd-65x9v | 0.05 | 20899 | 65854 | 0.32 |
| fms/redis-6b964c4446-vvltv | 0.05 | 65479 | 81682 | 0.80 |
| fms/backend-7bfdddbbbd-gmwq6 | 0.03 | 19135 | 62038 | 0.31 |
| monitoring/kps-kube-state-metrics-8566b6bb96-8b277 | 0.02 | 30203 | 47173 | 0.64 |

## backend /api/paths/catalog

| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |
|---|---|---|---|---|
| mindforge/postgres-0 | 4.75 | 13451240 | 10535947 | 1.28 |
| mindforge/backend-687b4dd9db-ghjxz | 1.84 | 2316395 | 3648613 | 0.63 |
| mindforge/redis-bcbfc9c88-khfrf | 0.30 | 285339 | 620494 | 0.46 |
| monitoring/kps-grafana-6b849b57bd-65x9v | 0.27 | 341742 | 585518 | 0.58 |
| fms/redis-6b964c4446-vvltv | 0.06 | 108853 | 111422 | 0.98 |
| monitoring/prometheus-kps-kube-prometheus-stack-prometheus-0 | 0.03 | 20115 | 59893 | 0.34 |
| fms/backend-7bfdddbbbd-gmwq6 | 0.03 | 20745 | 67759 | 0.31 |
| monitoring/kps-kube-prometheus-stack-operator-85bd65598-rqw54 | 0.02 | 11533 | 26049 | 0.44 |
