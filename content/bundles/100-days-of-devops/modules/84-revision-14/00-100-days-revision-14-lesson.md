---
kind: lesson
stable_key: 100-days/revision-14/lesson
course: 100-days-of-devops
section: revision-14
section_title: 'Revision & Test 14: days 66 to 70'
section_position: 84
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Revision 14: Metrics, Prometheus, PromQL, alert rules and Alertmanager (days 66 to 70)'
estimated_minutes: 15
source:
  - original
---

Five days that start the Observability block: how a number becomes a metric, how Prometheus collects and queries it, and how an alert reaches a person. Skim the recap, redo any lab you found slow, then take the test.

## Day 66: Metrics concepts

- A metric is a name plus labels plus a value; every label combination is a separate series, so unbounded labels (user IDs) exhaust memory.
- Counters only go up (use their rate), gauges move both ways, histograms are cumulative `_bucket{le}` counters plus `_sum` and `_count` (`+Inf` bucket equals `_count`). The text format is `# HELP`, `# TYPE`, then one sample per line; `promtool check metrics` lints it.
- Rate of a counter = increase / seconds; a drop between scrapes means a reset, so the increase is the new value.

## Day 67: Prometheus scraping

- `prometheus.yml`: `global` plus `scrape_configs` (job name, `static_configs`, optional labels). `job` and `instance` are added automatically; `up` is 1 or 0 per target.
- `promtool check config` before every deploy. Reload with SIGHUP or `POST /-/reload` (needs `--web.enable-lifecycle`); an invalid file leaves the old config running. The HTTP API (`/api/v1/targets`, `/api/v1/query`) is how you inspect it.

## Day 68: PromQL

- `rate(counter[5m])` first, then aggregate: `sum by (instance) (rate(...))`. `by` keeps the listed labels, `without` drops them.
- Ratios need the same labels on both sides; a comparison with a number filters. `histogram_quantile(0.95, sum by (le) (rate(x_bucket[5m])))` estimates a percentile by interpolating inside a bucket.

## Day 69: Alert rules

- Alert = `expr` + `for` + labels + annotations; pending until the condition holds for the whole `for`, then firing. Labels route, annotations describe (`{{ $labels.instance }}`, `{{ $value }}`).
- `promtool check rules` for syntax; recording rules (`record:`, naming `level:metric:operations`) precompute heavy expressions; `promtool test rules` replays synthetic series (`'0+900x20'`) and asserts alerts at chosen times, including that nothing fires early.

## Day 70: Alertmanager routing

- A route tree picks a receiver from labels: first matching child wins, `continue: true` lets one alert notify several receivers, no match uses the root receiver. `group_by` batches alerts; `group_wait`, `group_interval` and `repeat_interval` set timing.
- `amtool check-config` and `amtool config routes test --verify.receivers=...` test offline. Inhibition mutes targets while a source fires (always set `equal`); silences are temporary mutes created at run time.
