#!/bin/bash
test "$(kubectl get job pi -o jsonpath='{.status.succeeded}')" = "10"
