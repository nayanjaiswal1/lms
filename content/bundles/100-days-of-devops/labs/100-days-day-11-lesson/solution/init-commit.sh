cd /home/labuser/work/day-11
rm -rf shop
mkdir shop
cd shop
git init -q -b main
cp ../starter/README.md ../starter/hello.sh .
git add README.md hello.sh
git commit -q -m "Initial commit"
