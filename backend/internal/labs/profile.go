package labs

import "strconv"

type ImageProfile struct {
	Name string

	Elevated bool

	CPU      string
	MemoryMB int

	PidsLimit int

	Network string

	SkipPreWarm bool

	RequiresOrgAllowlist bool

	DiskGB int

	DockerMechanism string

	K8sRuntimeClass string

	K8sExtraVolume bool

	K8sExtraVolumeSizeGB int

	K8sInternetEgress bool
}

const ImageProfileNestedDocker = "nested-docker"

const ImageProfileDebugIDE = "debug-ide"

const ImageProfileCPUBurst = "cpu-burst"

func DebugIDEProfile() ImageProfile {
	return ImageProfile{
		Name:     ImageProfileDebugIDE,
		CPU:      DebugIDEContainerCPU,
		MemoryMB: DebugIDEContainerMemoryMB,
		DiskGB:   DebugIDEContainerDiskGB,
	}
}

func (p ImageProfile) AbuseCPUPercent() float64 {
	cores, err := strconv.ParseFloat(p.CPU, 64)
	if err != nil || cores <= 0 {
		cores, _ = strconv.ParseFloat(ContainerCPU, 64)
	}
	return AbuseCPUShare * cores * 100
}
