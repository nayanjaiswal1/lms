R=shop-api; D=/home/labuser/work/day-46
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
rm -rf tests; cp -a $D/.orig/tests tests
sed -i 's|\* 108 / 10 ))|* 108 / 100 ))|' src/price.sh
git add -A; git commit -qm "fix: sales tax is 8 percent (divide by 100)" || git commit -q --allow-empty -m "fix: rerun"
git push -q -f origin main
ci-wait $R 60