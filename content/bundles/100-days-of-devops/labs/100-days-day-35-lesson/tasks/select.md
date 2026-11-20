Nine pods `p1` to `p9` run in the `default` namespace with labels `env`, `tier` and sometimes `debug`. Using ONE label selector, list every pod whose `env` is `prod` or `staging` and whose `tier` is not `db`, and write the pod names, one per line, to `/home/labuser/work/day-35/selected.txt`.

Use `kubectl get pods --show-labels` to look at the data first. The selector must use set-based syntax (`in`, `!=`), not a list of names.
