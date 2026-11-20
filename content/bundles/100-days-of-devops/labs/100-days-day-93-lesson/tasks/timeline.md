In `/home/labuser/work/day-93/` the checkout service `orders-svc` fell over on 2026-03-02. `access.log` has one line per request (`time method path status latency`).

Write `/home/labuser/work/day-93/timeline.txt` with exactly two lines:

```
first_bad_minute=HH:MM
bad_endpoints=/path1,/path2
```

`first_bad_minute` is the first minute (UTC) after which **every** minute has 20 percent or more 5xx responses until the end of the log. A one minute blip that recovers does not count. `bad_endpoints` are the paths with 20 percent or more 5xx responses from that minute to the end, sorted alphabetically, comma separated, no spaces.
