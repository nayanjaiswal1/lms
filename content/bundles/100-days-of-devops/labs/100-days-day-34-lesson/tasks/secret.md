The file `password.txt` in `/home/labuser/work/day-34/` holds the database password. Create the Secret `db-creds` (type Opaque) with two keys: `username` with the value `app` and `password` with the exact content of `password.txt`.

Then look at how it is stored: `kubectl get secret db-creds -o yaml`, and decode the password with `base64 -d`.
