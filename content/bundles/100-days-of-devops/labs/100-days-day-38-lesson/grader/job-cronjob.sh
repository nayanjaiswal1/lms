j() { kubectl -n batch get job import -o jsonpath="$1" 2>/dev/null; }
[ "$(j '{.spec.completions}/{.spec.parallelism}/{.spec.backoffLimit}/{.spec.ttlSecondsAfterFinished}/{.spec.template.spec.restartPolicy}')" = "6/3/2/300/Never" ] || { echo "Job import needs completions 6, parallelism 3, backoffLimit 2, ttlSecondsAfterFinished 300, restartPolicy Never"; exit 1; }
[ "$(j '{.status.succeeded}')" = 6 ] || { echo "Job import has not completed 6 pods yet (succeeded: $(j '{.status.succeeded}'))"; exit 1; }
c() { kubectl -n batch get cronjob nightly-report -o jsonpath="$1" 2>/dev/null; }
[ "$(c '{.spec.schedule}/{.spec.concurrencyPolicy}/{.spec.startingDeadlineSeconds}/{.spec.successfulJobsHistoryLimit}/{.spec.failedJobsHistoryLimit}')" = "30 2 * * */Forbid/300/2/1" ] || { echo "CronJob nightly-report has the wrong schedule, concurrencyPolicy, startingDeadlineSeconds or history limits"; exit 1; }
[ "$(c '{.spec.jobTemplate.spec.template.spec.containers[0].image}')" = busybox:1.36 ] || { echo "CronJob nightly-report must use image busybox:1.36"; exit 1; }
cu=$(c '{.metadata.uid}')
[ -n "$cu" ] && [ "$(kubectl -n batch get job report-now -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].uid}' 2>/dev/null)" = "CronJob/$cu" ] || { echo "Job report-now must be created from the CronJob (kubectl create job --from=cronjob/...)"; exit 1; }
[ "$(kubectl -n batch get job report-now -o jsonpath='{.status.succeeded}')" = 1 ] || { echo "Job report-now has not completed yet"; exit 1; }
