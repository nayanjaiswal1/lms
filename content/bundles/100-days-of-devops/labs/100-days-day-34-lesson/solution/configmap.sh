cd /home/labuser/work/day-34
kubectl delete configmap app-config --ignore-not-found >/dev/null
kubectl create configmap app-config --from-literal=LOG_LEVEL=debug --from-file=app.properties
