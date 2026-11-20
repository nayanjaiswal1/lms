mkdir -p /home/labuser/work/www
echo "Server is up" > /home/labuser/work/www/index.html
docker run -d --name pythonweb -v /home/labuser/work/www:/var/www/html -w /var/www/html --network host python:3.12-alpine python3 -m http.server 8000