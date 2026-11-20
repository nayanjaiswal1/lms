docker run --rm --network host -v mydata:/data busybox:1.36 cat /data/proof.txt 2>/dev/null | grep -q "still here"
