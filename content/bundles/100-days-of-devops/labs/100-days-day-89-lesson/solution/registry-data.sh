cat > /home/labuser/work/day-89/policy/registries.rego <<'EOT'
package main
import rego.v1

pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
pod_spec := input.spec if input.kind == "Pod"

containers contains c if some c in pod_spec.containers
containers contains c if some c in pod_spec.initContainers

allowed(image) if startswith(image, data.registries.allowed[_])

deny contains msg if {
	some c in containers
	not allowed(c.image)
	msg := sprintf("%s: image %q is not from an allowed registry", [input.metadata.name, c.image])
}
EOT