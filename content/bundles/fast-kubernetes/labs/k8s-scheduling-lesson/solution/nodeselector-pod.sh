kubectl label node kwok-node disktype=ssd
cat > ssd-pod.yaml <<'Y'
apiVersion: v1
kind: Pod
metadata:
  name: ssd-pod
spec:
  nodeSelector:
    disktype: ssd
  containers:
  - name: nginx
    image: nginx:1.27
Y
kubectl apply -f ssd-pod.yaml
