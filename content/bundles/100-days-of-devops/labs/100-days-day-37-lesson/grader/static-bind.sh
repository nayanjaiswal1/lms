c() { kubectl -n storage get pvc db-claim -o jsonpath="$1" 2>/dev/null; }
[ "$(c '{.status.phase}/{.spec.volumeName}')" = "Bound/pv-data" ] || { echo "db-claim must be Bound to pv-data (found '$(c '{.status.phase}/{.spec.volumeName}')')"; exit 1; }
[ "$(c '{.spec.selector.matchLabels.tier}')" = db ] || { echo "db-claim must select volumes with matchLabels tier=db"; exit 1; }
[ "$(c '{.spec.accessModes[0]}/{.spec.resources.requests.storage}')" = "ReadWriteOnce/2Gi" ] || { echo "db-claim must request 2Gi with ReadWriteOnce"; exit 1; }
p() { kubectl -n storage get pod db -o jsonpath="$1" 2>/dev/null; }
[ "$(p '{.spec.volumes[?(@.persistentVolumeClaim.claimName=="db-claim")].name}')" != "" ] || { echo "pod db does not use the claim db-claim"; exit 1; }
[ "$(p '{.spec.containers[0].volumeMounts[0].mountPath}')" = /var/lib/postgresql/data ] || { echo "pod db must mount the claim at /var/lib/postgresql/data"; exit 1; }
[ "$(p '{.status.phase}')" = Running ] || { echo "pod db is not Running yet"; exit 1; }
