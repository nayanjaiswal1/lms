q() { kubectl -n team-a get resourcequota compute -o jsonpath="$1" 2>/dev/null; }
[ "$(q '{.spec.hard.pods}/{.spec.hard.requests\.cpu}/{.spec.hard.limits\.cpu}/{.spec.hard.requests\.memory}')" = "4/1/2/1Gi" ] || { echo "ResourceQuota compute must allow pods=4, requests.cpu=1, limits.cpu=2, requests.memory=1Gi"; exit 1; }
l() { kubectl -n team-a get limitrange defaults -o jsonpath="$1" 2>/dev/null; }
[ "$(l '{.spec.limits[0].type}/{.spec.limits[0].default.cpu}/{.spec.limits[0].default.memory}/{.spec.limits[0].defaultRequest.cpu}/{.spec.limits[0].defaultRequest.memory}')" = "Container/500m/256Mi/100m/128Mi" ] || { echo "LimitRange defaults must be type Container: default 500m/256Mi, defaultRequest 100m/128Mi"; exit 1; }
p() { kubectl -n team-a get pod plain -o jsonpath="$1" 2>/dev/null; }
[ -n "$(p '{.metadata.name}')" ] || { echo "pod plain not found in team-a"; exit 1; }
[ "$(p '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.limits.memory}')" = "100m/256Mi" ] || { echo "pod plain did not receive the LimitRange defaults (was the LimitRange created before the pod?)"; exit 1; }
case "$(p '{.metadata.annotations.kubernetes\.io/limit-ranger}')" in *LimitRanger*) ;; *) echo "pod plain was not defaulted by the LimitRanger plugin: do not set resources by hand"; exit 1;; esac
[ "$(q '{.status.used.pods}')" -ge 1 ] 2>/dev/null || { echo "the quota does not count any pod yet"; exit 1; }
