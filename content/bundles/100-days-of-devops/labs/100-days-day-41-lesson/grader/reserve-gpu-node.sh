ns=d41
t=$(kubectl get node node-b -o jsonpath='{range .spec.taints[*]}{.key}={.value}:{.effect}{"\n"}{end}' 2>/dev/null)
[ "$t" = "dedicated=gpu:NoSchedule" ] || { echo "node-b must carry exactly the taint dedicated=gpu:NoSchedule"; exit 1; }
tol=$(kubectl get deploy trainer -n $ns -o jsonpath='{range .spec.template.spec.tolerations[*]}{.key}|{.operator}|{.value}|{.effect}{"\n"}{end}' 2>/dev/null) || { echo "deployment trainer not found in namespace d41"; exit 1; }
echo "$tol" | grep -Eq '^dedicated\|(Equal\|gpu|Exists\|)\|(NoSchedule)?$' || { echo "trainer does not tolerate dedicated=gpu:NoSchedule"; exit 1; }
sel=$(kubectl get deploy trainer -n $ns -o jsonpath='{.spec.template.spec.nodeSelector.pool}')
aff=$(kubectl get deploy trainer -n $ns -o jsonpath='{.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[*].matchExpressions[*].key}')
{ [ "$sel" = gpu ] || echo "$aff" | grep -qx pool; } || { echo "trainer must be pinned to pool=gpu nodes (nodeSelector or node affinity)"; exit 1; }
pods() { kubectl get pods -n $ns -l app=$1 -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}'; }
n=$(pods trainer | grep -c '^node-b Running$')
[ "$n" = 3 ] || { echo "expected 3 trainer pods Running on node-b, found $n"; exit 1; }
[ "$(pods trainer | grep -vc '^node-b ')" = 0 ] || { echo "a trainer pod runs on another node"; exit 1; }
kubectl get deploy web -n $ns -o jsonpath='{.spec.template.spec.tolerations[*].key}' | grep -q dedicated && { echo "web must not tolerate the gpu taint"; exit 1; }
pods web | grep -q '^node-b ' && { echo "web pods are still on node-b: a NoSchedule taint does not evict pods that already run there"; exit 1; }
[ "$(pods web | grep -c ' Running$')" = 6 ] || { echo "web should still have 6 running pods"; exit 1; }
