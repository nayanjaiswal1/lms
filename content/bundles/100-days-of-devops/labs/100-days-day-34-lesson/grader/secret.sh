#!/bin/bash
D=/home/labuser/work/day-34
t=$(kubectl get secret db-creds -o jsonpath='{.type}|{.data.username}' 2>/dev/null) || { echo "Secret db-creds not found"; exit 1; }
test "$t" = "Opaque|$(printf app | base64)" || { echo "db-creds must be type Opaque with username app (got $t)"; exit 1; }
kubectl get secret db-creds -o jsonpath='{.data.password}' | base64 -d > /tmp/d34-sec.$$ 2>/dev/null
cmp -s /tmp/d34-sec.$$ "$D/.orig/password.txt"; r=$?; rm -f /tmp/d34-sec.$$
test $r = 0 || { echo "the key password must contain exactly the content of password.txt, without added characters"; exit 1; }
