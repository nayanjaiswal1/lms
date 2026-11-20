sed -i 's/db.mindforge.test/db2.mindforge.test/' configmap.yaml
kubectl apply -f configmap.yaml
