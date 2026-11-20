cat > todoingress.yaml <<'Y'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: todoingress
spec:
  ingressClassName: nginx
  rules:
  - host: todoapp.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: todosvc
            port:
              number: 80
Y
kubectl apply -f todoingress.yaml
