# Runbooks: Prometheus alerts

Rules live in `k8s/local-cluster-setup/monitoring/mindforge-alerts.yaml` (app) and `disk-alerts.yaml` (node);
`bash scripts/check-alerts.sh` runs `promtool test rules` and `amtool check-config` (CI runs it via
`check-deploy-config.sh`). Every alert carries a `runbook_url` annotation that points at a section below.

Alertmanager is off in `kps-values.yaml` (1 GB-class node). To turn it on: set `alertmanager.enabled: true`, put the
SMTP password in Secret `alertmanager-smtp` (key `smtp_pass`, mounted via
`alertmanager.alertmanagerSpec.secrets`), then
`kubectl -n monitoring create secret generic alertmanager-kps-alertmanager --from-file=alertmanager.yaml=k8s/local-cluster-setup/monitoring/alertmanager.yaml`.
Routing: group by `alertname,namespace`; critical repeats hourly, others every 4 h; email only (add a Slack receiver
the same way). Inhibition: critical mutes the same warning, `BackendDown` mutes its symptoms, `NodeDiskPressure`
mutes disk and backend alerts, so one outage sends one mail.

The pool alert uses 20 connections (80% of the default `pool_max_conns` 25); change it with
the pool size ([database-scaling.md](../database-scaling.md)). Certificate alerts need cert-manager metrics scraped.

## BackendDown
Prometheus cannot scrape `/metrics`. `kubectl -n mindforge get pods,events`; `kubectl -n mindforge logs deploy/backend --previous`. Usual causes: crash loop after a deploy (roll back: `helm rollback mindforge -n mindforge`), wrong `METRICS_TOKEN`.

## BackendNotReady
`/ready` pings Postgres. Check the database first (`kubectl -n mindforge get pods`, DB host reachable, connection budget in [database-scaling.md](../database-scaling.md)); the pod stays out of the Service until it passes.

## High5xxRate
`kubectl -n mindforge logs deploy/backend | grep '"status":5'` then group by route. A recent deploy is the first suspect; roll back with `helm rollback mindforge -n mindforge`.

## HighLatencyP95
Find the slow route in `mindforge_http_request_duration_seconds`, then the query in `pg_stat_statements` ([database-scaling.md](../database-scaling.md)). Check pool wait and node CPU.

## DBPoolNearlyExhausted
Requests wait for a connection. Look for a leaked or long query (`pg_stat_activity`), then raise `pool_max_conns` within the Postgres budget or add PgBouncer ([database-scaling.md](../database-scaling.md)).

## JobsFailing
Open `/platform/jobs`, filter by the handler in the alert, read the error of the latest dead run. Retry after fixing the cause ([ops-alerts.md](../ops-alerts.md)).

## JobQueueStalled
A due job has waited over 15 min. Check the worker logs (`kubectl -n mindforge logs deploy/backend | grep jobs`) and `/platform/jobs?status=running` for runs that never end, then Postgres locks. Restarting the backend requeues jobs held by a dead worker.

## CertificateExpiringSoon
`kubectl get certificate -A`, `kubectl describe certificate <name>`; check the ClusterIssuer and DNS-01 or the Cloudflare tunnel path. Renewal normally starts 30 days out; under 14 days means it is failing.
