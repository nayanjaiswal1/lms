package labs

import (
	"slices"
	"testing"
)

func TestIsolatedValidationNetwork(t *testing.T) {
	svc := NewDockerContainerService(map[string]ImageProfile{"nested:1": {Name: ImageProfileNestedDocker, Elevated: true}})
	for image, want := range map[string]string{"plain:1": "none", "nested:1": NoEgressNetwork} {
		args := svc.buildRunArgsNet("n", image, true)
		var got string
		for i, a := range args {
			if a == "--network" {
				got = args[i+1]
			}
		}
		if got != want {
			t.Errorf("%s validates on network %q, want %q", image, got, want)
		}
	}

	routed := NewDockerContainerService(nil).WithRoutedValidation().buildRunArgsNet("n", "plain:1", true)
	if !slices.Contains(routed, NoEgressNetwork) {
		t.Errorf("routed validation did not use %s: %v", NoEgressNetwork, routed)
	}
}
