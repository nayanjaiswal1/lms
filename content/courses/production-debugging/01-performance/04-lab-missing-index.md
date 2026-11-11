---
kind: lab
id_key: production-debugging/lab-dj-perf-missing-index
course: production-debugging
section: django-performance
section_title: "Performance"
section_position: 1
section_group: "Django"
title: "Lab: The staff order queue is slow on a big table"
position: 4
estimated_minutes: 45
source:
    - docs/debug-labs.md
max_duration: 90
hint_penalty_pct: 10
recipe: ../recipes/dj-perf-missing-index.yaml
---

Support says the status filtered order queue got slower as the table grew. Find the slow statement with `pg_stat_statements`, read its `EXPLAIN (ANALYZE, BUFFERS)` plan, and fix the cause. Then check the other usual suspects: an index the planner cannot use, stale statistics, and fetching more than you need.
