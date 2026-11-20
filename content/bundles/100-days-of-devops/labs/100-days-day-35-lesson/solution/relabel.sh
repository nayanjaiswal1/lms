kubectl label pods -l env=staging,tier=frontend env=prod --overwrite
kubectl label pods --all debug- >/dev/null
