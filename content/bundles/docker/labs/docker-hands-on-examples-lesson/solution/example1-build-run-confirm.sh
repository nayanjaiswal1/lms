mkdir -p /home/labuser/work && cd /home/labuser/work
cat > Dockerfile <<'EOF'
FROM nginx:1.27-alpine
RUN echo "<h1>Built from a Dockerfile</h1>" > /usr/share/nginx/html/index.html
EXPOSE 80
EOF
docker build --network=host -t mysite .
docker run -d --name mysite --network host mysite
