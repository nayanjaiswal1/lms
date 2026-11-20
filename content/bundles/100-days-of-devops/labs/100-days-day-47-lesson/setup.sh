#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-47
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo site-docs "$D/site-docs" >/dev/null
  cd "$D/site-docs"
  mkdir -p docs src
  printf '# Guide\n\nHow to use the site.\n' > docs/guide.md
  printf '#!/bin/bash\necho "serving the site"\n' > src/app.sh
  printf '# site-docs\n' > README.md
  git add -A && git commit -qm "initial: docs and app" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  echo "Your repository is in site-docs/. Workflows go in .gitea/workflows/. Helpers: ci-status site-docs, ci-logs site-docs [job], ci-latest site-docs" > "$D/README.txt"
  touch "$D/.seeded"
fi
