#!/bin/bash
test -z "$(kubectl get node node2 -o jsonpath='{.spec.unschedulable}')"
