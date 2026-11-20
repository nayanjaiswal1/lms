The Deployment `batch` in namespace `d45-batch` wants 4 pods but only 2 exist. Find out why (look at the Deployment's ReplicaSet events and the namespace's quota).

The team agreed 6 pods is a fair limit for this namespace. Set the quota `pods-quota` to allow 6 pods. Do not delete it. All 4 pods must end up Running.
