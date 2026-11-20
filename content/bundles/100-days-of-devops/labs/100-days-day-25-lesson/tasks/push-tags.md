Two images are built locally in this lab: `app:1.0` and `app:2.0` (`docker images app`). The registry on `localhost:5000` is empty (`curl -s localhost:5000/v2/_catalog`).

Push the local image `app:1.0`, unchanged, to `localhost:5000/team/app` as the tag `1.0`, and make the tag `latest` point at the same image.
