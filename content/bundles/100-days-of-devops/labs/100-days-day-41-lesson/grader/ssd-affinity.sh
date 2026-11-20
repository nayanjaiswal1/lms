ns=d41
ssd=$(kubectl get nodes -l disk=ssd -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' | sort | tr '\n' ' ')
[ "$ssd" = "node-a node-c " ] || { echo "exactly node-a and node-c must carry disk=ssd, found: $ssd"; exit 1; }
kubectl get deploy cache -n $ns >/dev/null 2>&1 || { echo "deployment cache not found"; exit 1; }
ex=$(kubectl get deploy cache -n $ns -o jsonpath='{range .spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[*].matchExpressions[*]}{.key}|{.operator}|{.values}{"\n"}{end}')
echo "$ex" | grep -Fxq 'disk|In|["ssd"]' || { echo "cache needs a required node affinity: disk In [ssd]"; exit 1; }
[ -z "$(kubectl get deploy cache -n $ns -o jsonpath='{.spec.template.spec.nodeName}{.spec.template.spec.nodeSelector}')" ] || { echo "use node affinity, not nodeName or nodeSelector"; exit 1; }
p=$(kubectl get pods -n $ns -l app=cache -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}')
[ "$(echo "$p" | grep -cE '^node-(a|c) Running$')" = 2 ] || { echo "both cache pods must be Running on node-a or node-c, found: $p"; exit 1; }
