R=secure-pipe; D=/home/labuser/work/day-52
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
SHA=$(git ls-remote http://127.0.0.1:3300/actions/checkout.git refs/tags/v4 | cut -f1)
sed -i "s|actions/checkout@main|actions/checkout@$SHA # v4|" .gitea/workflows/build.yml
git add -A; git commit -qm "ci: pin actions/checkout to a commit"; git push -q -f origin main
ci-wait $R 60
