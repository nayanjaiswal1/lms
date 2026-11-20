#!/bin/bash
kubectl get pods -l tier=web -o name | grep -qx pod/firstpod
