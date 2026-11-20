With the default behaviour the first failing job cancels the jobs that have not finished. Change `matrix.yml` so that **all six combinations always run to completion**, push it, and wait for the run.

The outcome must be: exactly one job failed (`test (strict, Asia/Kolkata)`), the other five succeeded, and none was cancelled or skipped.
