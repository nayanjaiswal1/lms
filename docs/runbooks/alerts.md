# Runbooks: Prometheus alerts

Rules live in `k8s/local-cluster-setup/monitoring/mindforge-alerts.yaml` (app) and `disk-alerts.yaml` (node);
`bash scripts/check-alerts.sh` runs `promtool test rules` and `amtool check-config` (CI runs it via
`check-deploy-config.sh`). Every alert carries a `runbook_url` annotation that points at a section below.

`scripts/setup-monitoring.sh` applies the rules, and `pod-monitors.yaml` makes Prometheus scrape the backend (with
`METRICS_TOKEN`, which `deploy-k8s.sh` generates) and Traefik. `deploy-ideapad.sh` runs it when a monitoring file changed.

Alert mail is off until the owner turns it on, once, on the k3s host:

1. Put `ALERT_EMAIL=<your inbox>` in the app secrets file (`~/mindforge-secrets/secrets.ideapad.env`); `SMTP_USER` and
   `SMTP_PASS` are already there. Deploy, so the values reach the cluster.
2. `sudo env KUBECONFIG=/etc/rancher/k3s/k3s.yaml ALERTMANAGER=1 bash scripts/setup-monitoring.sh`
3. Send a test: `kubectl -n monitoring exec <alertmanager pod> -c alertmanager -- amtool alert add alertname=Test severity=critical --alertmanager.url=http://localhost:9093`.

Step 2 adds an Alertmanager pod (128 MB limit) and copies the mail account into two Secrets in `monitoring`. Later runs
refresh them. To turn it off, delete Secret `alertmanager-mindforge` and set `alertmanager.enabled=false` on the release.
Routing: group by `alertname,namespace`; critical repeats hourly, others every 4 h; `Watchdog` (always firing by design) and
info alerts are dropped; email only (add a Slack receiver the same way). Inhibition: critical mutes the same warning, `BackendDown` mutes its symptoms, `NodeDiskPressure`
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
