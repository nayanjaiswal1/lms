cat > /home/labuser/work/day-89/policy/images.rego <<'EOT'
package main
import rego.v1

pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
pod_spec := input.spec if input.kind == "Pod"

containers contains c if some c in pod_spec.containers
containers contains c if some c in pod_spec.initContainers

good_image(image) if contains(image, "@sha256:")
good_image(image) if {
	parts := split(image, "/")
	last := parts[count(parts) - 1]
	contains(last, ":")
	not endswith(last, ":latest")
}

deny contains msg if {
	some c in containers
	not good_image(c.image)
	msg := sprintf("%s: image %q needs a version tag or digest, not latest", [input.metadata.name, c.image])
}
EOT
