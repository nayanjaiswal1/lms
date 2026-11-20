ns=d41
c=$(kubectl get deploy api -n $ns -o jsonpath='{range .spec.template.spec.topologySpreadConstraints[*]}{.maxSkew}|{.topologyKey}|{.whenUnsatisfiable}|{.labelSelector.matchLabels.app}{"\n"}{end}' 2>/dev/null) || { echo "deployment api not found"; exit 1; }
echo "$c" | grep -Fxq '1|topology.kubernetes.io/zone|DoNotSchedule|api' || { echo "api needs a topologySpreadConstraint: maxSkew 1, zone key, DoNotSchedule, labelSelector app=api"; exit 1; }
zones=$(kubectl get nodes -o go-template='{{range .items}}{{.metadata.name}} {{index .metadata.labels "topology.kubernetes.io/zone"}}{{"\n"}}{{end}}')
pods=$(kubectl get pods -n $ns -l app=api -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}')
echo "$pods" | grep -vq ' Running$' && { echo "all api pods must be Running"; exit 1; }
r=$(awk 'NR==FNR{z[$1]=$2;next}{c[z[$1]]++}END{for(k in c)print k"="c[k]}' <(echo "$zones") <(echo "$pods") | sort | tr '\n' ' ')
[ "$r" = "z1=2 z2=2 z3=2 " ] || { echo "expected 2 api pods in each of z1, z2, z3, found: $r"; exit 1; }
