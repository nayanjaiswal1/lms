Add a lifecycle configuration to `mf-assets` with two enabled rules:

1. id `expire-logs`: objects under the prefix `logs/` expire (are deleted) 30 days after creation.
2. id `trim-old-versions`: for the whole bucket, noncurrent versions (old versions) expire 14 days after they stop being current.

Write your configuration JSON in `/home/labuser/work/day-77/lifecycle.json` and apply it.
