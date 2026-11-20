kubectl patch deploy report -n d45 -p '{"spec":{"template":{"spec":{"nodeSelector":null}}}}'
kubectl set resources deploy worker -n d45 --requests=cpu=500m,memory=256Mi
kubectl scale deploy report worker -n d45 --replicas=2
