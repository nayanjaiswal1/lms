The saved dataset is two hours of a service (June 1 2025, 12:00 to 14:00 UTC): the counter `http_requests_total` with a `code` label, 0.1 percent failing (status 500) most of the time and 10 percent failing between minute 80 and minute 100. Start Prometheus on it with `./start-prom.sh > prom.log 2>&1 &`. Write a PromQL expression to `/home/labuser/work/day-75/sli.promql` for the availability SLI: the fraction (between 0 and 1) of requests over the previous hour that did **not** fail with a 5xx status, for the whole service as a single value.


The checker evaluates your expression at three moments of the dataset (`1748782800` at minute 60, `1748784600` at minute 90 and `1748785800` at minute 110) and compares each result with the correct one. The three correct values are different.
