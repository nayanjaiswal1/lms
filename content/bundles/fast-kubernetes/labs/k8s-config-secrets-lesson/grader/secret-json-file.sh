#!/bin/bash
kubectl get secret mysecret4 -o jsonpath='{.data.config\.json}' | base64 -d | grep -q apiKey
