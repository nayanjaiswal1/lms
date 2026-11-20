[ "$(kubectl -n batch get job import -o jsonpath='{.spec.completions}/{.spec.parallelism}/{.spec.backoffLimit}/{.spec.ttlSecondsAfterFinished}' 2>/dev/null)" = "6/3/2/300" ] || kubectl -n batch delete job import --ignore-not-found >/dev/null
kubectl -n batch apply -f - <<'EOF'
apiVersion: batch/v1
kind: Job
metadata: {name: import}
spec:
  completions: 6
  parallelism: 3
  backoffLimit: 2
  ttlSecondsAfterFinished: 300
  template:
    spec:
      restartPolicy: Never
      containers: [{name: import, image: "busybox:1.36", command: [echo, import]}]
---
apiVersion: batch/v1
kind: CronJob
metadata: {name: nightly-report}
spec:
  schedule: "30 2 * * *"
  concurrencyPolicy: Forbid
  startingDeadlineSeconds: 300
  successfulJobsHistoryLimit: 2
  failedJobsHistoryLimit: 1
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: Never
          containers: [{name: report, image: "busybox:1.36", command: [echo, report]}]
EOF
cu=$(kubectl -n batch get cronjob nightly-report -o jsonpath='{.metadata.uid}')
[ "$(kubectl -n batch get job report-now -o jsonpath='{.metadata.ownerReferences[0].uid}' 2>/dev/null)" = "$cu" ] || { kubectl -n batch delete job report-now --ignore-not-found >/dev/null; kubectl -n batch create job report-now --from=cronjob/nightly-report >/dev/null; }
for i in $(seq 1 30); do [ "$(kubectl -n batch get job import -o jsonpath='{.status.succeeded}')" = 6 ] && [ "$(kubectl -n batch get job report-now -o jsonpath='{.status.succeeded}')" = 1 ] && break; sleep 1; done
