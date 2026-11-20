The nodes `kwok-node`, `node-a` and `node-c` are in the zones `z1`, `z2` and `z3` (label `topology.kubernetes.io/zone`). The `api` Deployment (`api.yaml`, 6 replicas) must tolerate losing a zone.

Add a **topology spread constraint** to its pod template: `maxSkew: 1`, topology key `topology.kubernetes.io/zone`, `whenUnsatisfiable: DoNotSchedule`, selecting the pods by `app: api`. Apply it. The check wants 2 pods in each zone.
