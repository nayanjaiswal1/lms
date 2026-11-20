cat > /home/labuser/work/Dockerfile <<'EOF'
FROM nginx:1.27-alpine
RUN echo "<h1>Built from a Dockerfile</h1>" > /usr/share/nginx/html/index.html
EXPOSE 80
EOF
