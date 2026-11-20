#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-64
mkdir -p "$D"
printf '[app]\napp1 ansible_connection=local\n' > "$D/inventory.ini"
