The `shop` Deployment in namespace `d42` should follow its load. This sandbox has no metrics server, so the autoscaler shows `<unknown>` for the current value, but the objects are validated and stored exactly as on a real cluster.

1. CPU based autoscaling is a percentage of the pod's CPU **request**, and `shop` has none. Add `resources.requests.cpu: 100m` to the container in `shop.yaml` and apply it.
2. Create a HorizontalPodAutoscaler named `shop` for that Deployment: at least 2 and at most 10 replicas, target average CPU utilization 60 percent.
