D=/home/labuser/work/day-21
mkdir -p $D/v11 && cd $D/v11
echo "hello from day 21" > hello.txt
printf 'FROM app:1.0\nCOPY hello.txt /srv/hello.txt\n' > Dockerfile
docker rmi app:1.1 >/dev/null 2>&1 || true
docker build -q -t app:1.1 . >/dev/null