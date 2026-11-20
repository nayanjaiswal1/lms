Marketing expects a peak of **300 requests per second**. One instance must never run above **70 percent** of its measured maximum (30 percent headroom for spikes, failures and deploys).

Write `/home/labuser/work/day-97/plan.txt` with `instances=<N>`, the number of instances needed (round up), and the line `headroom_percent=30`. Use the maximum from your own `results.csv`.
