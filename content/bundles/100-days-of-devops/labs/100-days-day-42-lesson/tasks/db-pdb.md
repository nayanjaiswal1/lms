The `db` Deployment (4 replicas, label `app=db`) must never drop below 3 running pods during node drains and upgrades. Create a PodDisruptionBudget named `db-pdb` in namespace `d42` for it.

The check reads what the cluster computed from your budget: it must cover the 4 pods and allow exactly one voluntary disruption at a time.
