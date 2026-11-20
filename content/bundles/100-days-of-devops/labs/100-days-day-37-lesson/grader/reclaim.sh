orig=$(cat /home/labuser/work/day-37/.orig/pv-keep.uid 2>/dev/null)
v() { kubectl get pv pv-keep -o jsonpath="$1" 2>/dev/null; }
[ -n "$(v '{.metadata.name}')" ] || { echo "pv-keep no longer exists"; exit 1; }
[ "$(v '{.metadata.uid}')" = "$orig" ] || { echo "pv-keep was deleted and recreated: the original volume must be reused"; exit 1; }
[ "$(v '{.spec.persistentVolumeReclaimPolicy}/{.metadata.labels.data}')" = "Retain/precious" ] || { echo "pv-keep must keep its Retain policy and its labels"; exit 1; }
kubectl -n storage get pvc archive-claim >/dev/null 2>&1 && { echo "the claim archive-claim still exists"; exit 1; }
c() { kubectl -n storage get pvc restored -o jsonpath="$1" 2>/dev/null; }
[ "$(c '{.status.phase}/{.spec.volumeName}/{.spec.storageClassName}')" = "Bound/pv-keep/archive" ] || { echo "claim restored must be Bound to pv-keep with class archive"; exit 1; }
[ "$(v '{.spec.claimRef.name}')" = restored ] || { echo "pv-keep is not reserved for the claim restored"; exit 1; }
