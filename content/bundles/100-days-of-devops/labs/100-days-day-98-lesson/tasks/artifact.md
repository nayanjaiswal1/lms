Add `make build`. It must create `dist/app-<VERSION>.tar.gz` (the version is read from the `VERSION` file) containing **exactly** `main.py` and `VERSION`, and `dist/app-<VERSION>.sha256` in `sha256sum` format that verifies with `cd dist && sha256sum -c app-<VERSION>.sha256`.

The build must be **reproducible**: building the same source twice, even at different times, gives a byte-identical archive. Fix the file times, ownership and order in `tar`, and keep `gzip` from writing a timestamp (`-n`).
