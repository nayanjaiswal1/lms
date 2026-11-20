docker volume create mydata
docker run --rm --network host -v mydata:/data busybox:1.36 sh -c "echo 'still here' > /data/proof.txt"