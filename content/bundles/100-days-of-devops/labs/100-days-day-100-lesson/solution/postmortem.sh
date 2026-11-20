cd /home/labuser/work/day-100
n=$(awk '$4 >= 500' logs/app.log | wc -l)
first=$(awk '$4 >= 500 {print substr($1, 12, 8); exit}' logs/app.log)
last=$(awk '$4 >= 500 {t = substr($1, 12, 8)} END {print t}' logs/app.log)
cat > postmortem.md <<EOF2
# Postmortem: orders failed for large quantities after release 1.2.0

## Summary
Release 1.2.0 of the orders service made every order with a quantity above ten fail with a 500 error. It was rolled back by redeploying 1.1.0, after which orders succeeded again.

## Impact
Failed requests: $n
Started: $first
Mitigated: $last
Customers ordering more than ten items received an error; smaller orders were not affected.

## Timeline
- $first first failed request after the deploy of 1.2.0
- $first the error is visible in logs/app.log, no alert fired
- $last the rollback to 1.1.0 is live and the last failed request is logged

## Root cause
Release 1.2.0 changed the pricing function so that a quantity above ten raised an exception (the bulk pricing table was missing). The unit tests only covered small quantities, so the pipeline did not catch it.

## Resolution
We redeployed artifact 1.1.0 with deploy.sh. The permanent fix is to restore bulk pricing and to cover it with tests.

## What went well
Logs made the cause clear within minutes, the artifacts of earlier releases were kept, and the scripted deploy made the rollback a single command.

## What went wrong
No test covered large quantities, the health check only looked at /healthz, and no alert fired on the rising error ratio, so the failures were found by reading logs.

## Action items
- owner: orders team due: next sprint action: add unit tests for quantities above ten
- owner: platform team due: next sprint action: add an alert on the error ratio using scrape.sh
- owner: platform team due: next sprint action: deploy new releases to a canary first and roll back automatically on errors
EOF2