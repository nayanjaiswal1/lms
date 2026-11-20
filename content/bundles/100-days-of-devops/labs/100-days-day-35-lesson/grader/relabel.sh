#!/bin/bash
n=$(kubectl get pods -o name | wc -l)
test "$n" = 9 || { echo "expected the 9 original pods, found $n: relabel the pods, do not delete them"; exit 1; }
l=$(kubectl get pods -l debug -o name | wc -l)
test "$l" = 0 || { echo "$l pods still have the debug label"; exit 1; }
e=$(kubectl get pods -o jsonpath='{range .items[*]}{.metadata.name}={.metadata.labels.env} {end}' | tr ' ' '\n' | sort | tr '\n' ' ')
want="p1=prod p2=prod p3=prod p4=prod p5=prod p6=staging p7=dev p8=dev p9=prod "
test "$e" = "$want" || { echo "env labels are wrong (got: $e)"; exit 1; }
