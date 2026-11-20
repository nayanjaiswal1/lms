The service account `reporter` in the namespace `reports` should be able to `get`, `list` and `watch` Pods in `reports` through the Role `pod-reader` and the RoleBinding `reporter-binding`, but the team says it gets "forbidden". There are **two** mistakes in the existing objects. Find and fix them (edit or recreate those objects; do not add a new, broader grant).

When fixed, `reporter` can read Pods in `reports` only: no Secrets, no write access, nothing in other namespaces.
