i() { kubectl -n shop get ingress shop -o jsonpath="$1" 2>/dev/null; }
[ "$(i '{.spec.ingressClassName}/{.spec.rules[0].host}')" = "nginx/shop.example.com" ] || { echo "Ingress shop needs ingressClassName nginx and the host shop.example.com"; exit 1; }
[ "$(i '{.spec.tls[0].hosts[0]}/{.spec.tls[0].secretName}')" = "shop.example.com/shop-tls" ] || { echo "TLS for shop.example.com must use the secret shop-tls"; exit 1; }
paths=$(i '{range .spec.rules[0].http.paths[*]}{.path}|{.pathType}|{.backend.service.name}|{.backend.service.port.number}{"\n"}{end}')
sp() { kubectl -n shop get svc "$1" -o jsonpath='{.spec.ports[0].port}'; }
echo "$paths" | grep -qx "/api|Prefix|api-svc|$(sp api-svc)" || { echo "path /api (Prefix) must go to api-svc on the port the Service exposes ($(sp api-svc))"; exit 1; }
echo "$paths" | grep -qx "/|Prefix|web-svc|$(sp web-svc)" || { echo "path / (Prefix) must go to web-svc on the port the Service exposes ($(sp web-svc))"; exit 1; }
[ "$(echo "$paths" | grep -c .)" = 2 ] || { echo "the Ingress must have exactly the two paths /api and /"; exit 1; }
! kubectl -n shop get ingress -o yaml | grep -q admin-svc || { echo "admin-svc must not be exposed by any Ingress"; exit 1; }
