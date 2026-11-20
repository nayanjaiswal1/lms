A service listens on `http://127.0.0.1:18970/`. Write `/home/labuser/work/day-97/load.sh` (executable) that load tests it with `ab` (ApacheBench) at concurrency 1, 2, 4, 8 and 16, **at least 200 requests per level**, and writes `results.csv` next to the script:

```
concurrency,rps,p95_ms
1,<requests per second>,<95th percentile latency in ms>
2,...
```

Then run it. The check compares your numbers with a fresh measurement of the live service and with the number of requests the service has really served, so the file cannot be typed by hand.
