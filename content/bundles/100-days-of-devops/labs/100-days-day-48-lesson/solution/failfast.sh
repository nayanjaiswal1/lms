R=matrix-lab; D=/home/labuser/work/day-48
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
grep -q 'fail-fast' .gitea/workflows/matrix.yml || sed -i '/^    strategy:/a\      fail-fast: false' .gitea/workflows/matrix.yml
git add -A; git commit -qm "ci: let every matrix job finish" || git commit -q --allow-empty -m "ci: rerun"
git push -q -f origin main
ci-wait $R 60
