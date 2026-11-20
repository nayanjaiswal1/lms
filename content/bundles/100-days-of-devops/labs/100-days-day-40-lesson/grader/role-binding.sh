# RBAC evaluator: this cluster does not enforce RBAC, so compute what the stored Roles and bindings grant.
R='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{range .rules}}R|{{$k}}|{{$ns}}|{{$n}}|{{range .apiGroups}}<{{.}}>{{end}}|{{range .resources}}<{{.}}>{{end}}|{{range .verbs}}<{{.}}>{{end}}|{{range .resourceNames}}<{{.}}>{{end}}
{{end}}{{end}}'
B='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{$rk := .roleRef.kind}}{{$rn := .roleRef.name}}{{range .subjects}}B|{{$k}}|{{$ns}}|{{$n}}|{{$rk}}|{{$rn}}|{{.kind}}|{{or .namespace ""}}|{{.name}}
{{end}}{{end}}'
DUMP=$({ kubectl get roles,clusterroles -A -o go-template="$R"; kubectl get rolebindings,clusterrolebindings -A -o go-template="$B"; } 2>/dev/null)
# can SUBJECT VERB GROUP RESOURCE NAMESPACE [RESOURCENAME]; SUBJECT is sa/NAMESPACE/NAME, user/NAME or group/NAME
can() {
  printf '%s\n' "$DUMP" | awk -F'|' -v subj="$1" -v verb="$2" -v grp="$3" -v res="$4" -v ns="$5" -v rn="$6" '
    function has(set, x) { return index(set, "<" x ">") > 0 }
    BEGIN { split(subj, s, "/"); sk = s[1]; if (sk == "sa") { sns = s[2]; sname = s[3] } else sname = s[2] }
    $1 == "R" { nr[$2 "|" $3 "|" $4]++; i = nr[$2 "|" $3 "|" $4]; rg[$2 "|" $3 "|" $4, i] = $5; rr[$2 "|" $3 "|" $4, i] = $6; rv[$2 "|" $3 "|" $4, i] = $7; rx[$2 "|" $3 "|" $4, i] = $8 }
    $1 == "B" { nb++; bk[nb] = $2; bns[nb] = $3; brk[nb] = $5; brn[nb] = $6; sk2[nb] = $7; sn2[nb] = $8; sm2[nb] = $9 }
    END {
      for (b = 1; b <= nb; b++) {
        m = 0
        if (sk == "sa") {
          if (sk2[b] == "ServiceAccount" && sn2[b] == sns && sm2[b] == sname) m = 1
          if (sk2[b] == "Group" && (sm2[b] == "system:serviceaccounts" || sm2[b] == "system:serviceaccounts:" sns || sm2[b] == "system:authenticated")) m = 1
        } else if (sk == "user") {
          if ((sk2[b] == "User" && sm2[b] == sname) || (sk2[b] == "Group" && sm2[b] == "system:authenticated")) m = 1
        } else {
          if (sk2[b] == "Group" && (sm2[b] == sname || sm2[b] == "system:authenticated")) m = 1
        }
        if (!m) continue
        if (bk[b] == "RoleBinding" && (bns[b] == "" || bns[b] != ns)) continue
        key = (brk[b] == "Role") ? "Role|" bns[b] "|" brn[b] : "ClusterRole||" brn[b]
        for (i = 1; i <= nr[key]; i++) {
          if (!(has(rv[key, i], verb) || has(rv[key, i], "*"))) continue
          if (!(has(rg[key, i], grp) || has(rg[key, i], "*"))) continue
          if (!(has(rr[key, i], res) || has(rr[key, i], "*"))) continue
          if (rx[key, i] != "" && (rn == "" || !has(rx[key, i], rn))) continue
          found = 1
        }
      }
      exit found ? 0 : 1
    }'
}
# want / deny assert that a permission is granted or refused, and exit 1 with a message otherwise
where() { [ -n "$1" ] && echo "in namespace $1" || echo "cluster-wide"; }
want() { can "$@" || { echo "$1 should be allowed to $2 $4 $(where "$5")"; exit 1; }; }
deny() { ! can "$@" || { echo "$1 must NOT be allowed to $2 $4 $(where "$5")"; exit 1; }; }
me=sa/apps/ci-deployer
kubectl -n apps get serviceaccount ci-deployer >/dev/null 2>&1 || { echo "ServiceAccount ci-deployer not found in apps"; exit 1; }
for v in get list watch create update patch; do want $me $v apps deployments apps; done
for v in get list watch; do want $me $v "" pods apps; done
deny $me delete apps deployments apps
deny $me delete "" pods apps
deny $me create "" pods apps
deny $me get "" secrets apps
deny $me list "" secrets apps
deny $me get apps deployments team-x
deny $me get apps deployments ""
deny $me update apps deployments/scale apps
printf '%s\n' "$DUMP" | grep -E '^R\|Role\|apps\|deployer\|' | grep -q '<\*>' && { echo "the Role deployer must not use wildcards"; exit 1; }
printf '%s\n' "$DUMP" | grep -qE '^B\|RoleBinding\|apps\|ci-deployer-binding\|Role\|deployer\|ServiceAccount\|apps\|ci-deployer$' || { echo "RoleBinding ci-deployer-binding must bind Role deployer to ServiceAccount apps/ci-deployer"; exit 1; }
