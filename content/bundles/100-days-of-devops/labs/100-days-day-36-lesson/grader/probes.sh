d() { kubectl get deployment shop -o jsonpath="$1" 2>/dev/null; }
[ "$(d '{.spec.replicas}')" = 2 ] || { echo "deployment shop with 2 replicas not found"; exit 1; }
c='{.spec.template.spec.containers[0]'
[ "$(d "$c.ports[0].containerPort}")" = 8080 ] || { echo "container port 8080 is not declared"; exit 1; }
[ "$(d "$c.startupProbe.httpGet.path}:$c.startupProbe.httpGet.port}")" = "/healthz:8080" ] || { echo "startupProbe must be an HTTP GET on /healthz port 8080"; exit 1; }
sp=$(d "$c.startupProbe.periodSeconds}"); sf=$(d "$c.startupProbe.failureThreshold}")
[ "$(( ${sp:-10} * ${sf:-3} ))" -ge 60 ] || { echo "startup budget is $(( ${sp:-10} * ${sf:-3} ))s (period x failureThreshold), it must be at least 60s"; exit 1; }
[ "$(d "$c.livenessProbe.httpGet.path}:$c.livenessProbe.httpGet.port}")" = "/healthz:8080" ] || { echo "livenessProbe must be an HTTP GET on /healthz port 8080"; exit 1; }
lf=$(d "$c.livenessProbe.failureThreshold}"); [ "${lf:-3}" -ge 3 ] || { echo "livenessProbe failureThreshold must be at least 3"; exit 1; }
[ "$(d "$c.readinessProbe.httpGet.path}:$c.readinessProbe.httpGet.port}")" = "/ready:8080" ] || { echo "readinessProbe must be an HTTP GET on /ready port 8080"; exit 1; }
rp=$(d "$c.readinessProbe.periodSeconds}"); [ "${rp:-10}" -le 10 ] || { echo "readinessProbe periodSeconds must be at most 10"; exit 1; }
li=$(d "$c.livenessProbe.initialDelaySeconds}"); [ "${li:-0}" -le 10 ] || { echo "do not cover the slow start with initialDelaySeconds: that is what the startupProbe is for"; exit 1; }
[ "$(kubectl get pods -l app=shop --no-headers 2>/dev/null | grep -c ' Running ')" -ge 2 ] || { echo "the shop pods are not running yet (label them app=shop)"; exit 1; }
