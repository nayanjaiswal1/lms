The orders service is live on port 18991 and customers are complaining. `logs/app.log` has one line per request (`time method path status`, UTC) and `deploy.log` lists the deploys. Do not guess: read the evidence.

Write `/home/labuser/work/day-100/findings.txt` with four lines:

```
culprit_release=<the release that caused it>
bad_endpoint=<the one path whose requests fail, without the query string>
first_error=<HH:MM:SS of the first response with a status of 500 or more>
trigger=<qty_over_10 | every_request | random>
```

`trigger` says which requests fail: only those whose `qty` is above 10, every request, or random ones. Compare the failed requests with the ones that succeeded.
