#!/bin/bash
# A job that takes a few seconds; two copies must never overlap.
echo run >> /home/labuser/work/day-07/slow.log
sleep 3
