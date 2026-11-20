openssl req -x509 -nodes -days 30 -newkey rsa:2048 -keyout tls.key -out tls.crt -subj "/CN=todoapp.com" 2>/dev/null
kubectl create secret tls todo-tls --cert=tls.crt --key=tls.key
kubectl patch ingress todoingress --type=merge -p '{"spec":{"tls":[{"hosts":["todoapp.com"],"secretName":"todo-tls"}]}}'