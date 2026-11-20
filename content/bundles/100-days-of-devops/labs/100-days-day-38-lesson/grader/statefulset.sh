n() { kubectl -n stateful "$@" 2>/dev/null; }
[ "$(n get service db -o jsonpath='{.spec.clusterIP}')" = None ] || { echo "Service db must be headless (clusterIP: None)"; exit 1; }
[ "$(n get service db -o jsonpath='{.spec.selector.app}/{.spec.ports[0].port}')" = "db/5432" ] || { echo "Service db must select app=db and expose 5432"; exit 1; }
s() { n get statefulset db -o jsonpath="$1"; }
[ "$(s '{.spec.replicas}/{.spec.serviceName}')" = "3/db" ] || { echo "StatefulSet db needs 3 replicas and serviceName db"; exit 1; }
[ "$(s '{.spec.volumeClaimTemplates[0].metadata.name}/{.spec.volumeClaimTemplates[0].spec.storageClassName}/{.spec.volumeClaimTemplates[0].spec.resources.requests.storage}')" = "data/manual/1Gi" ] || { echo "volumeClaimTemplates must define claim data: 1Gi from class manual"; exit 1; }
[ "$(s '{.spec.template.spec.containers[0].volumeMounts[0].name}:{.spec.template.spec.containers[0].volumeMounts[0].mountPath}')" = "data:/var/lib/postgresql/data" ] || { echo "the container must mount volume data at /var/lib/postgresql/data"; exit 1; }
[ "$(n get pods -o jsonpath='{range .items[*]}{.metadata.name}:{.status.phase} {end}')" = "db-0:Running db-1:Running db-2:Running " ] || { echo "pods db-0, db-1 and db-2 must all be Running"; exit 1; }
[ "$(n get pvc -o jsonpath='{range .items[*]}{.metadata.name}:{.status.phase} {end}')" = "data-db-0:Bound data-db-1:Bound data-db-2:Bound " ] || { echo "claims data-db-0..2 must all be Bound"; exit 1; }
