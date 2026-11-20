cat > cleanup-job.yaml <<'Y'
apiVersion: batch/v1
kind: Job
metadata:
  name: cleanup
spec:
  ttlSecondsAfterFinished: 300
  template:
    spec:
      restartPolicy: Never
      containers:
      - name: cleanup
        image: busybox:1.36
        command: ["sh", "-c", "echo done"]
Y
kubectl apply -f cleanup-job.yaml
