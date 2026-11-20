kubectl delete secret db-creds --ignore-not-found >/dev/null
kubectl create secret generic db-creds --from-literal=username=app --from-file=password=/home/labuser/work/day-34/password.txt
