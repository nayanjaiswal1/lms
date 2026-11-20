Write and apply a CronJob named `backup` that:
- runs every day at **02:30**
- never runs two copies at the same time
- uses image `busybox:1.36` with command `["sh", "-c", "echo backing up"]` and restartPolicy `OnFailure`
