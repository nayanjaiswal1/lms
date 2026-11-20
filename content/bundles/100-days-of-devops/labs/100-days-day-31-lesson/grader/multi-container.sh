#!/bin/bash
p=$(kubectl get pod shared -o jsonpath='{.spec.initContainers[*].name}|{.spec.containers[*].name}|{.spec.volumes[*].name}|{.spec.volumes[0].emptyDir}' 2>/dev/null) || { echo "pod shared not found"; exit 1; }
case "$p" in "prep|app logger|workdir|{}"|"prep|logger app|workdir|{}") ;; *) echo "names or volume wrong (init|containers|volumes|emptyDir = $p)"; exit 1;; esac
m=$(kubectl get pod shared -o jsonpath='{range .spec.initContainers[*]}{.image}:{.volumeMounts[*].name}:{.volumeMounts[*].mountPath} {end}{range .spec.containers[*]}{.name}={.image}:{.volumeMounts[*].name}:{.volumeMounts[*].mountPath} {end}')
for want in "busybox:1.36:workdir:/work" "app=nginx:1.27:workdir:/work" "logger=busybox:1.36:workdir:/work"; do
  case " $m" in *"$want"*) ;; *) echo "every container needs the right image and workdir mounted at /work (got: $m)"; exit 1;; esac
done
c=$(kubectl get pod shared -o jsonpath='{.spec.initContainers[0].command[*]} {.spec.initContainers[0].args[*]}')
case "$c" in *"echo ready > /work/ready"*) ;; *) echo "the init container must run: echo ready > /work/ready (got: $c)"; exit 1;; esac
