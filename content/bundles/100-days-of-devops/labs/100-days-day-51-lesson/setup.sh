#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-51
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo pkg-lab "$D/pkg-lab" >/dev/null
  cd "$D/pkg-lab"
  mkdir -p src scripts
  printf '#!/bin/bash\necho "pkg-lab 1.0"\n' > src/app.sh; chmod +x src/app.sh
  printf 'Small tool used to practise packaging.\n' > src/README.txt
  printf '1.0.0\n' > VERSION
  printf '# pkg-lab\n\nRelease artifacts are attached to the releases of this repository.\n' > README.md
  printf 'dist/\n' > .gitignore
  git add -A && git commit -qm "initial: tool and version file" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  echo "Repository: pkg-lab/. Releases API: /api/v1/repos/student/pkg-lab/releases (assets are listed in each release). The job token comes from \${{ secrets.GITHUB_TOKEN }}; give the job permissions: contents: write." > "$D/README.txt"
  touch "$D/.seeded"
fi
