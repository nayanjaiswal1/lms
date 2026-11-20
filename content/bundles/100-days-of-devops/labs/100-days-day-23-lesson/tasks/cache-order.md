`/home/labuser/work/day-23/py/Dockerfile` copies everything before installing. Fix the order so that

- changing `requirements.txt` re-runs the `pip install`, and
- changing only the application source (`app.py`, `greeting.txt`) leaves the install layer cached.

Keep `RUN pip install -r requirements.txt`, make sure the app source still ends up in the image (`docker run --rm IMAGE` prints the greeting), and keep `CMD` in exec form. Rebuild twice with `docker build -t day23-py py` and look for `CACHED` in the output. The check does exactly that with new file contents.
