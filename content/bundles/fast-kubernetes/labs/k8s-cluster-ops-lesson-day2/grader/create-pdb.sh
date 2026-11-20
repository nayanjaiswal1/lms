#!/bin/bash
test "$(kubectl get pdb web-pdb -o jsonpath='{.spec.minAvailable} {.spec.selector.matchLabels.app}')" = "3 web"
