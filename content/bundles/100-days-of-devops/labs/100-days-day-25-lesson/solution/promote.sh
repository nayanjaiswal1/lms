R=localhost:5000/team/app
docker tag app:2.0 $R:2.0
docker tag app:2.0 $R:latest
docker tag app:1.0 $R:stable
docker push -q $R:2.0 >/dev/null
docker push -q $R:latest >/dev/null
docker push -q $R:stable >/dev/null