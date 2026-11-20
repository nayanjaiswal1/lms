d() { kubectl -n ops get daemonset node-agent -o jsonpath="$1" 2>/dev/null; }
[ "$(d '{.status.desiredNumberScheduled}/{.status.numberReady}')" = "2/2" ] || { echo "node-agent must run ready on 2 nodes (desired $(d '{.status.desiredNumberScheduled}'), ready $(d '{.status.numberReady}'))"; exit 1; }
nodes=$(kubectl -n ops get pods -l app=node-agent -o jsonpath='{range .items[*]}{.spec.nodeName}{"\n"}{end}' | sort | tr '\n' ' ')
[ "$nodes" = "kwok-node node-gpu " ] || { echo "the pods must run on kwok-node and node-gpu, one each (found: $nodes)"; exit 1; }
[ "$(d '{.spec.template.spec.tolerations[*].key}')" = dedicated ] || { echo "tolerate exactly the key dedicated, no catch-all toleration"; exit 1; }
[ "$(d '{.spec.template.spec.tolerations[0].operator}/{.spec.template.spec.tolerations[0].effect}')" != "Exists/" ] || { echo "the toleration must name the effect NoSchedule"; exit 1; }
[ "$(d '{.spec.updateStrategy.type}/{.spec.updateStrategy.rollingUpdate.maxUnavailable}')" = "RollingUpdate/1" ] || { echo "updateStrategy must be RollingUpdate with maxUnavailable 1"; exit 1; }
