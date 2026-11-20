Create a Deployment named `shop` with three replicas of the image `nginx:1.26`. Its pods must carry the label `app=shop`, and the Deployment's selector must match that label.

Afterwards run `kubectl get deployment,rs,pods -l app=shop` and follow the chain Deployment, ReplicaSet, Pods.
