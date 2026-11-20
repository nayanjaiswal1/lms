#!/bin/bash
# A "build" that hides its own failures. Make it stop at the first problem.
D=/home/labuser/work/day-10
mkdir -p "$D/build"
cd "$D/build"
missing_cmd_xyz | sort > sorted.txt
echo "release $RELEASE_NAME" > note.txt
echo "BUILD DONE"
