kubectl apply -n shop -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata: {name: shop}
spec:
  ingressClassName: nginx
  tls:
  - hosts: [shop.example.com]
    secretName: shop-tls
  rules:
  - host: shop.example.com
    http:
      paths:
      - path: /api
        pathType: Prefix
        backend: {service: {name: api-svc, port: {number: 8080}}}
      - path: /
        pathType: Prefix
        backend: {service: {name: web-svc, port: {number: 80}}}
EOF
