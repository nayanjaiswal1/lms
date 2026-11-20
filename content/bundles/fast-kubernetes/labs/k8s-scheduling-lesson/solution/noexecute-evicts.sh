kubectl taint node kwok-node version=new:NoExecute
for i in $(seq 1 30); do kubectl get pod toleratedpod1 >/dev/null 2>&1 || break; sleep 1; done
