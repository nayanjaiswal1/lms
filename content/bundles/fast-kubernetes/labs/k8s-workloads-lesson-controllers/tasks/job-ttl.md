Write `cleanup-job.yaml` for a Job named `cleanup` (image `busybox:1.36`, command `["sh", "-c", "echo done"]`, restartPolicy `Never`) that deletes itself **300 seconds** after it finishes. Apply it.
