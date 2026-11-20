Read the stored password with `kubectl get secret mysecret -o jsonpath='{.data.db_password}'` and decode it with `base64 -d`. Save the decoded value to `~/work/decoded.txt`.
