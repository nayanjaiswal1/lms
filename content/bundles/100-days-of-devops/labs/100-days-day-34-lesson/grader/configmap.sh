#!/bin/bash
D=/home/labuser/work/day-34
l=$(kubectl get configmap app-config -o jsonpath='{.data.LOG_LEVEL}' 2>/dev/null) || { echo "ConfigMap app-config not found"; exit 1; }
test "$l" = debug || { echo "LOG_LEVEL must be debug (got '$l')"; exit 1; }
kubectl get configmap app-config -o jsonpath='{.data.app\.properties}' > /tmp/d34-cm.$$
cmp -s /tmp/d34-cm.$$ "$D/app.properties"; r=$?; rm -f /tmp/d34-cm.$$
test $r = 0 || { echo "the key app.properties must contain exactly the content of $D/app.properties"; exit 1; }
