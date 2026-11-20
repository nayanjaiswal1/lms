In the namespace `prod`, create two NetworkPolicies:

1. `default-deny`: selects **every** pod of the namespace and denies all ingress (policy type `Ingress` only, no rules)
2. `allow-frontend-to-db`: selects the pods with the label `app=db` and allows ingress **only** from pods with the label `role=frontend` (from the same namespace) to TCP port `5432`. Policy type `Ingress` only

Nothing here is enforced (no network plugin), so the check reads your policies.
