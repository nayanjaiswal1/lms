The Deployment `secure` in namespace `d45-secure` has 2 replicas but no pods. The namespace enforces the `restricted` Pod Security Standard. Find the rejection reason in the ReplicaSet events.

Fix the **Deployment** so the pods are admitted (run as non-root with a user id, `seccompProfile: RuntimeDefault`, no privilege escalation, drop all capabilities). Do not weaken or remove the namespace label.
