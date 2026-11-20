docker run -d --name mysite --network host mysite:latest
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:80