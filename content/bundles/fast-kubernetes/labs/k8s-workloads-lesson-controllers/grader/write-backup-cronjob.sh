#!/bin/bash
test "$(kubectl get cronjob backup -o jsonpath='{.spec.schedule}|{.spec.concurrencyPolicy}|{.spec.jobTemplate.spec.template.spec.containers[0].image}')" = "30 2 * * *|Forbid|busybox:1.36"
