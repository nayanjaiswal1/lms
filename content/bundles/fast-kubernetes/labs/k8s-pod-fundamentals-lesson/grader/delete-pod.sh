#!/bin/bash
kubectl get pod firstpod >/dev/null 2>&1 || exit 1
! kubectl get pod mypod >/dev/null 2>&1
