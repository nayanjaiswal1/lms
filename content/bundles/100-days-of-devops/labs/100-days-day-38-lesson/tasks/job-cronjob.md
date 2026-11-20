In the namespace `batch`:

1. create the Job `import` (image `busybox:1.36`, command `echo import`, `restartPolicy: Never`) that must finish `6` pods in total, run `3` at a time, retry a failed pod at most `2` times (`backoffLimit`) and delete itself `300` seconds after it finishes (`ttlSecondsAfterFinished`). Let it complete
2. create the CronJob `nightly-report` (same image, command `echo report`) that runs at 02:30 every day (`30 2 * * *`), never lets two runs overlap (`concurrencyPolicy: Forbid`), may start up to `300` seconds late (`startingDeadlineSeconds`), and keeps `2` successful and `1` failed jobs in its history
3. start one run right now from the CronJob, with the name `report-now`, without waiting for 02:30
