In `/home/labuser/work/day-34/` is the file `app.properties`. Create the ConfigMap `app-config` with two keys:

- `LOG_LEVEL` with the value `debug`
- `app.properties` holding the exact content of that file

Show it with `kubectl get configmap app-config -o yaml`.
