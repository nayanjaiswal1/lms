The service exposes Prometheus style text on `/metrics`: `app_requests_total` and `app_errors_total` (responses with status 500 or more). Write `/home/labuser/work/day-99/scrape.sh` (executable): `./scrape.sh [METRICS_URL]` (default `http://127.0.0.1:${PORT:-18990}/metrics`). It computes the error ratio `errors / requests` in percent (0 when there are no requests) and prints exactly one line:

- `OK error_ratio=N.NN%` and exit 0 below 1 percent
- `WARNING error_ratio=N.NN%` and exit 1 from 1 percent up to (not including) 5 percent
- `CRITICAL error_ratio=N.NN%` and exit 2 from 5 percent up
- `UNKNOWN <reason>` and exit 3 when the metrics cannot be read
