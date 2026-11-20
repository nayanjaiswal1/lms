for p in guaranteed:Guaranteed burstable:Burstable besteffort:BestEffort; do
  n=${p%%:*}; want=${p##*:}
  got=$(kubectl -n qos get pod "$n" -o jsonpath='{.status.qosClass}' 2>/dev/null) || { echo "pod $n not found in namespace qos"; exit 1; }
  [ "$got" = "$want" ] || { echo "pod $n has QoS class '$got', expected $want"; exit 1; }
done
r() { kubectl -n qos get pod "$1" -o jsonpath="$2"; }
[ "$(r guaranteed '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.limits.cpu}/{.spec.containers[0].resources.requests.memory}/{.spec.containers[0].resources.limits.memory}')" = "250m/250m/128Mi/128Mi" ] || { echo "guaranteed needs cpu 250m and memory 128Mi as both request and limit"; exit 1; }
[ "$(r burstable '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.requests.memory}/{.spec.containers[0].resources.limits.memory}/{.spec.containers[0].resources.limits.cpu}')" = "100m/64Mi/256Mi/" ] || { echo "burstable needs requests 100m/64Mi, a 256Mi memory limit and no CPU limit"; exit 1; }
