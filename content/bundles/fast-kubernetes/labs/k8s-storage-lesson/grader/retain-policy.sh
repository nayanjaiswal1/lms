#!/bin/bash
! kubectl get pvc mysqlclaim >/dev/null 2>&1 || exit 1
test "$(kubectl get pv mysqlpv -o jsonpath='{.status.phase}')" = "Released"
