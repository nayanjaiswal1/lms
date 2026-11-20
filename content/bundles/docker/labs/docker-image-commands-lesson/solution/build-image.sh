printf 'FROM alpine:3.20\nCMD ["echo", "hello from myimage"]\n' > /home/labuser/work/Dockerfile
cd /home/labuser/work && docker build --network=host -t myimage:latest .
