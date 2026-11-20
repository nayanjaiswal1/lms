docker tag alpine:3.20 localhost:5000/myimage:latest
docker push localhost:5000/myimage:latest
docker rmi localhost:5000/myimage:latest
docker pull localhost:5000/myimage:latest