kubectl patch deployment payments -n shop --type=json -p '[{"op":"remove","path":"/spec/template/spec/nodeSelector"}]'
kubectl rollout status deployment/payments -n shop --timeout=60s
