---
kind: lesson
stable_key: 100-days/revision-20/lesson
course: 100-days-of-devops
section: revision-20
section_title: 'Revision & Test 20: days 96 to 100'
section_position: 120
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Revision 20: Rollback, capacity and the capstone (days 96 to 100)'
estimated_minutes: 15
source:
  - original
---

The last block of the course: how to undo a bad change, how to know what a system can carry, and the three capstone days that put build, deploy, observe and incident response together. Skim the recap, then take the final test.

## Day 96: Rollback and disaster recovery

- Keep old releases on disk. Roll back by moving a `current` symlink: create the new link under a temporary name and `mv -T` it over `current` so the switch is atomic. Order releases by version (`sort -V`) and go back to the newest **healthy** older release, not blindly to the previous one.
- RPO is the data you can lose (set by backup frequency); RTO is the downtime you can accept (set by restore speed). Measure both in a drill. Verify the checksum of a backup before using it, fall back to the previous one when it is damaged, and refuse to restore over existing files.

## Day 97: Capacity and load testing

- Vary concurrency and read throughput and p95 latency. Throughput climbs, then flattens at the knee while latency keeps growing (queueing). Percentiles beat averages.
- Capacity = demand / (headroom factor x measured capacity of one instance), rounded up. Plan to run at 60 to 70 percent of the maximum so spikes, a lost instance and deploys fit.

## Day 98: Capstone, the pipeline

- Lint and tests as `make` targets that can really fail; build once into a reproducible, checksummed artifact (fixed mtime, owner and order for `tar`, `gzip -n`); `make ci` runs lint, test, build in order, fails fast, cleans first and writes a report, and leaves no artifact after a failure.

## Day 99: Capstone, deploy and observe

- A deploy unpacks next to the live release, switches atomically, restarts, and proves the new **version** answers. A health gate with automatic rollback turns a bad release into a blip and exits non-zero.
- Alert on a symptom: error ratio = errors / requests, a warning and a critical threshold, and `UNKNOWN` (exit 3) when the data cannot be read.

## Day 100: Capstone, incident and postmortem

- Diagnose: when did it start, what is affected, what changed just before. Mitigate with the smallest reversible step (rollback), verify with a live request, keep the evidence. Then write a blameless postmortem: impact with numbers from the logs, a timeline, the root cause, what went well and wrong, and action items with an owner and a due date, at least one of which prevents a repeat.
