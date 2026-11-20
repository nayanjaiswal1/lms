A deny-list has to grow with every new junk file. In `/home/labuser/work/day-24/ctx2` write `.dockerignore` as an **allow-list**: ignore everything and then re-include only what the image needs. `ctx2` has the same copy-and-list Dockerfile as `ctx`; the image must contain exactly `requirements.txt`, `src/main.py` and `src/pkg/util.py`. (`Dockerfile` and `.dockerignore` are always sent to the builder, but an ignored file is not copied into the image.)

Check it with `docker build -t ctx2-check ctx2 && docker run --rm ctx2-check`.
