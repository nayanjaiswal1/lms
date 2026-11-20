R=pkg-lab; D=/home/labuser/work/day-51
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
API=http://127.0.0.1:3300/api/v1/repos/student/$R
ci-curl -s -X DELETE $API/releases/tags/v1.0.1 >/dev/null; ci-curl -s -X DELETE $API/tags/v1.0.1 >/dev/null
echo 1.0.1 > VERSION
git add -A; git commit -q --allow-empty -m "release: 1.0.1"; git push -q origin main
ci-wait $R 80
echo "Notes added after the release." >> src/README.txt
git add -A; git commit -qm "docs: notes"; git push -q origin main
ci-wait $R 80