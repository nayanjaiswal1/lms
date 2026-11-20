Write down the pod names (`kubectl get pods -l app=frontend`), then delete **all** of them with one command:
`kubectl delete pods -l app=frontend`. Run `kubectl get pods -l app=frontend` again and compare the names.
