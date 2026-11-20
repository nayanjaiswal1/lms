Scan the dependencies of the service: `trivy fs --scanners vuln --severity HIGH,CRITICAL --skip-db-update svc`. Edit `svc/requirements.txt` so every vulnerability that has a fixed version is gone (keep the same three packages).

One finding has no fixed version at all. Record that single decision in `svc/.trivyignore.yaml` with the trivy ignore format: the vulnerability `id`, a `statement` that explains why you accept it (25 characters or more), and an `expired_at` date between tomorrow and 120 days from now. Do not ignore anything that can be fixed.
