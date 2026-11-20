Create a pod named `shared` with:

- an init container `prep` (image `busybox:1.36`) that runs `sh -c "echo ready > /work/ready"`
- two regular containers: `app` (`nginx:1.27`) and `logger` (`busybox:1.36`, command `sleep 3600`)
- one `emptyDir` volume named `workdir`, mounted at `/work` in all three containers
