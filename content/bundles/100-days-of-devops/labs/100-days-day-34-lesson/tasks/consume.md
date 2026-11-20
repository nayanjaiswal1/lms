Create a pod `cfg-pod` (image `nginx:1.27`) that uses the configuration without copying values into the manifest:

- the environment variable `LOG_LEVEL` taken from the key `LOG_LEVEL` of the ConfigMap `app-config`
- the environment variable `DB_PASSWORD` taken from the key `password` of the Secret `db-creds`
- the ConfigMap `app-config` mounted as a volume at `/etc/app`
