In the namespace `shop`, create the Ingress `shop` for the class `nginx` that:

- serves the host `shop.example.com`
- sends the path `/api` (type `Prefix`) to the Service `api-svc` and the path `/` (type `Prefix`) to the Service `web-svc`
- terminates TLS for `shop.example.com` with the secret `shop-tls`

The Services already exist: look at their ports (`kubectl -n shop get svc`) and use the port each Service really exposes. The Service `admin-svc` must not be reachable from outside.
