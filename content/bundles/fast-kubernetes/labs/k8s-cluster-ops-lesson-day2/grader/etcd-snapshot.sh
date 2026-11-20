#!/bin/bash
f=/home/labuser/work/etcd-backup.db
test -s "$f" && ETCDCTL_API=3 etcdctl snapshot status "$f" >/dev/null 2>&1
