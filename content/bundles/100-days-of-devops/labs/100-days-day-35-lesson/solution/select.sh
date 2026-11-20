kubectl get pods -l 'env in (prod,staging),tier!=db' -o name | sed 's|pod/||' > /home/labuser/work/day-35/selected.txt
