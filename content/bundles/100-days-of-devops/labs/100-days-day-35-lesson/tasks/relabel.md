Change the labels of the running pods in place, without deleting any pod:

1. every pod with `env=staging` AND `tier=frontend` must get `env=prod`
2. the label `debug` must be removed from ALL pods

Use selectors so that one command changes several pods. All nine pods must still exist afterwards, and pods that did not match (for example `p6`, `p7`, `p8`) must keep their `env`.
