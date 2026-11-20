Flapping is the classic autoscaling problem. Extend the `shop` autoscaler (edit `hpa.yaml` and apply it) with a `behavior` section:

- scale **down**: wait for a stabilization window of 300 seconds and remove at most 50 percent of the pods per 60 seconds (policy type `Percent`)
- scale **up**: add at most 4 pods per 60 seconds (policy type `Pods`)

Keep the replica limits and the CPU target from the previous task.
