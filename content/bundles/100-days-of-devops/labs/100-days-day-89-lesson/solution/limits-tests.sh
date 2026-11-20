D=/home/labuser/work/day-89/policy
cat > "$D/resources.rego" <<'EOT'
package main
import rego.v1

pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
pod_spec := input.spec if input.kind == "Pod"

containers contains c if some c in pod_spec.containers
containers contains c if some c in pod_spec.initContainers

deny contains msg if {
	some c in containers
	some res in ["cpu", "memory"]
	not c.resources.limits[res]
	msg := sprintf("%s: container %s has no %s limit", [input.metadata.name, c.name, res])
}
EOT
cat > "$D/resources_test.rego" <<'EOT'
package main
import rego.v1

ok := {"kind": "Deployment", "metadata": {"name": "t"}, "spec": {"template": {"spec": {"containers": [{"name": "c", "image": "x:1", "resources": {"limits": {"cpu": "1", "memory": "1Gi"}}}]}}}}

test_complete_is_allowed if count(deny) == 0 with input as ok

test_missing_memory_is_denied if {
	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits/memory"}])
	count(deny) > 0 with input as i
}

test_missing_cpu_is_denied if {
	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits/cpu"}])
	count(deny) > 0 with input as i
}

test_no_resources_is_denied if {
	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources"}])
	count(deny) > 0 with input as i
}

test_init_container_without_limits_is_denied if {
	i := json.patch(ok, [{"op": "add", "path": "/spec/template/spec/initContainers", "value": [{"name": "i", "image": "x:1"}]}])
	count(deny) > 0 with input as i
}

test_bare_pod_without_limits_is_denied if {
	pod := {"kind": "Pod", "metadata": {"name": "p"}, "spec": {"containers": [{"name": "c", "image": "x:1"}]}}
	count(deny) > 0 with input as pod
}
EOT
