#!/bin/bash
! kubectl get pod web-2 >/dev/null 2>&1 || exit 1
! kubectl get pod web-3 >/dev/null 2>&1 || exit 1
kubectl get pvc www-web-2 www-web-3 >/dev/null 2>&1
