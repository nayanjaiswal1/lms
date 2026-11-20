The pipeline deploys applications into the namespace `apps`. Create there:

1. the ServiceAccount `ci-deployer`
2. the Role `deployer` that allows exactly: `get`, `list`, `watch`, `create`, `update` and `patch` on `deployments` (API group `apps`), and `get`, `list` and `watch` on `pods`
3. the RoleBinding `ci-deployer-binding` that binds the Role to the service account

The account must not be able to delete anything, read Secrets, or do anything outside `apps`. Do not use wildcards.
