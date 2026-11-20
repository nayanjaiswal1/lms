cd /home/labuser/work/day-12/app
git switch -q -C feature/login main
echo "login form" > login.txt
git add login.txt
git commit -q -m "Add login form"
