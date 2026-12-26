package labs

import "fmt"

func ResolveImageProfiles(names map[string]string, nestedRuntime, nestedRuntimeClass string) (map[string]ImageProfile, error) {
	mechanism := "rootless-dind"
	if nestedRuntime == "sysbox-runc" {
		mechanism = "sysbox-runc"
	}
	catalog := map[string]ImageProfile{
		ImageProfileDebugIDE: DebugIDEProfile(),
		ImageProfileCPUBurst: {Name: ImageProfileCPUBurst, CPU: CPUBurstContainerCPU},
		ImageProfileNestedDocker: {
			Name:                 ImageProfileNestedDocker,
			Elevated:             true,
			CPU:                  NestedContainerCPU,
			MemoryMB:             NestedContainerMemoryMB,
			PidsLimit:            NestedContainerPidsLimit,
			DiskGB:               NestedContainerDiskGB,
			Network:              NestedLabNetwork,
			SkipPreWarm:          true,
			RequiresOrgAllowlist: true,
			DockerMechanism:      mechanism,
			K8sRuntimeClass:      nestedRuntimeClass,
			K8sExtraVolume:       true,
			K8sExtraVolumeSizeGB: NestedContainerDiskGB,
		},
	}
	out := make(map[string]ImageProfile, len(names))
	for image, profileName := range names {
		profile, ok := catalog[profileName]
		if !ok {
			return nil, fmt.Errorf("labs: LABS_IMAGE_PROFILES image %q references unknown profile %q", image, profileName)
		}
		out[image] = profile
	}
	return out, nil
}
