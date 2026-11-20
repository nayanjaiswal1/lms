#!/bin/bash
d=$(kubectl get deployment shop -o jsonpath='{.spec.replicas}|{.status.readyReplicas}|{.spec.template.spec.containers[0].image}|{.spec.selector.matchLabels.app}|{.spec.template.metadata.labels.app}' 2>/dev/null) || { echo "deployment shop not found"; exit 1; }
test "$d" = "3|3|nginx:1.26|shop|shop" || { echo "shop must have 3 ready replicas of nginx:1.26 selecting app=shop (replicas|ready|image|selector|pod label = $d)"; exit 1; }
n=$(kubectl get pods -l app=shop -o name | wc -l)
test "$n" = 3 || { echo "expected 3 pods labelled app=shop, found $n"; exit 1; }
