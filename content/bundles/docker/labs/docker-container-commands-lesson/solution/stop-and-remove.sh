docker run -d --network host --name tempbox alpine:3.20 sleep 3600
docker rm -f tempbox
