h=$(helm history legacy -n d43 --max 20 -o yaml 2>/dev/null) || { echo "release legacy not found in namespace d43"; exit 1; }
n=$(echo "$h" | grep -c '^- ')
[ "$n" -ge 3 ] || { echo "the history has $n revisions; an upgrade followed by a rollback makes at least 3"; exit 1; }
echo "$h" | grep -Fq 'description: Upgrade complete' || { echo "no upgrade in the history of legacy"; exit 1; }
echo "$h" | grep -Fq 'description: Rollback to 1' || { echo "the history has no 'Rollback to 1' entry"; exit 1; }
[ "$(kubectl get deploy legacy -n d43 -o jsonpath='{.spec.template.spec.containers[0].image}')" = "nginx:1.25" ] || { echo "legacy must run nginx:1.25 again"; exit 1; }
[ "$(helm status legacy -n d43 -o yaml | grep -c '^  status: deployed')" = 1 ] || { echo "release legacy is not in the deployed state"; exit 1; }
