R=localhost:5000/team/app
docker tag app:1.0 $R:1.0
docker tag app:1.0 $R:latest
docker push -q $R:1.0 >/dev/null
docker push -q $R:latest >/dev/null
