Read `results.csv`. As concurrency grows, throughput climbs and then flattens while latency keeps growing: the **knee** is the smallest concurrency whose throughput is within 25 percent of the maximum you measured.

Write `/home/labuser/work/day-97/knee.txt` with two lines: `knee_concurrency=<level>` and `max_rps=<the highest rps in results.csv, rounded to a whole number>`.
