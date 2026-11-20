cd ~/work/shop-release
mkdir -p .githooks
printf '#!/bin/sh\nhead -1 "$1" | grep -qE "^[A-Z]+-[0-9]+: .+" || { echo "commit-msg: subject must look like SHOP-42: Describe change" >&2; exit 1; }\n' > .githooks/commit-msg
chmod +x .githooks/commit-msg
git config core.hooksPath .githooks
