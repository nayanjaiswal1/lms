ns=d45
run() { kubectl get pods -n $ns -l app=$1 -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$'; }
for a in report worker; do
  [ "$(kubectl get deploy $a -n $ns -o jsonpath='{.spec.replicas}' 2>/dev/null)" = 2 ] || { echo "deployment $a must exist with 2 replicas"; exit 1; }
  [ "$(run $a)" = 2 ] || { echo "$a: expected 2 Running pods, found $(run $a)"; exit 1; }
done
cpu=$(kubectl get deploy worker -n $ns -o jsonpath='{.spec.template.spec.containers[0].resources.requests.cpu}')
[ -n "$cpu" ] || { echo "worker must keep a CPU request"; exit 1; }
echo "$cpu" | awk '{v=$0; if (v ~ /m$/) {sub(/m$/,"",v); v=v/1000} exit !(v>0 && v<=4)}' || { echo "worker CPU request $cpu is not between 0 and 4 cores"; exit 1; }
