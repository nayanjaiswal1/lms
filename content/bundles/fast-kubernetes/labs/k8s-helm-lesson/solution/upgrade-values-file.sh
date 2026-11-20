cd /home/labuser/work
printf 'replicaCount: 3\nimage:\n  tag: "1.27"\n' > prod-values.yaml
helm upgrade web ./webapp -f prod-values.yaml
