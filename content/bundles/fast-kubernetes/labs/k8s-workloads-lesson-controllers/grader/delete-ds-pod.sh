#!/bin/bash
P=$(kubectl get pods -l name=fluentd-elasticsearch --field-selector spec.nodeName=node2 -o jsonpath='{.items[0].metadata.creationTimestamp}')
N=$(kubectl get node node2 -o jsonpath='{.metadata.creationTimestamp}')
test -n "$P" && [ $(( $(date -d "$P" +%s) - $(date -d "$N" +%s) )) -ge 3 ]
