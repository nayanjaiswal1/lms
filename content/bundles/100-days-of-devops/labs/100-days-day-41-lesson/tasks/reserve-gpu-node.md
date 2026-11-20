`node-b` is the GPU machine (it has the label `pool=gpu`). Only the `trainer` Deployment in namespace `d41` may run there, and everything else must stay off it.

1. Taint `node-b` with `dedicated=gpu:NoSchedule`.
2. Edit `trainer.yaml` so its pods tolerate that taint and are pinned to nodes labelled `pool=gpu`, then apply it.
3. The `web` Deployment is already running, and some of its pods landed on `node-b` before you tainted it. Move them off.

The check wants all three `trainer` pods running on `node-b` and no `web` pod there.
