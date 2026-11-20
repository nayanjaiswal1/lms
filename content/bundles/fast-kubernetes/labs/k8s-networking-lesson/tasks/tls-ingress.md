Create a self-signed certificate and store it in a TLS Secret named `todo-tls`:
```
openssl req -x509 -nodes -days 30 -newkey rsa:2048 -keyout tls.key -out tls.crt -subj "/CN=todoapp.com"
kubectl create secret tls todo-tls --cert=tls.crt --key=tls.key
```
Then add a `tls` section to `todoingress` for host `todoapp.com` using that Secret, and apply it again.
