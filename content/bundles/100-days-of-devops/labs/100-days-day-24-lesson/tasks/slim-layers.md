`/home/labuser/work/day-24/size/Dockerfile` makes a 15 MB file, packs it into an archive, unpacks it into `/opt/tool` and deletes the leftovers, each in its own layer. The deletes save nothing. Build it (`docker build -t slim size`) and compare `docker images slim` with the 15 MB of real content, then look at `docker history slim`. (The `dd` line stands in for a download: the lab has no internet.)

Rewrite the Dockerfile so that the image still starts `FROM alpine:3.20` and still holds `/opt/tool/tool.bin` (the same 15,000,000 bytes), but `/tmp` stays empty and the image is no bigger than the base plus that one file. The temporary files must never reach a layer.

`hadolint --failure-threshold info size/Dockerfile` must also pass.
