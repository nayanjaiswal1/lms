kubectl create secret docker-registry regcred --docker-server=registry.mindforge.test --docker-username=ci --docker-password=token123
cat > private-pod.yaml <<'Y'
apiVersion: v1
kind: Pod
metadata:
  name: private-pod
spec:
  imagePullSecrets:
  - name: regcred
  containers:
  - name: app
    image: registry.mindforge.test/team/app:1.0
Y
kubectl apply -f private-pod.yaml