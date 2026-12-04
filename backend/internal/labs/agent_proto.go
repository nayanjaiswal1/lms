package labs

const (
	AgentPathContainers = "/v1/containers"

	AgentSuffixExec        = "/exec"
	AgentSuffixExecCapture = "/exec-capture"
	AgentSuffixRunning     = "/running"
	AgentSuffixPause       = "/pause"
	AgentSuffixUnpause     = "/unpause"
	AgentSuffixStats       = "/stats"
)

const (
	AgentKindLab        = "lab"
	AgentKindWarm       = "warm"
	AgentKindValidation = "validation"
)

const (
	AgentExecUser  = "user"
	AgentExecSetup = "setup"
)

const (
	AgentMaxExecTimeoutSec = 600
	AgentMaxCaptureBytes   = 64 * 1024 * 1024
	AgentMaxRequestBytes   = 8 * 1024 * 1024
)

type AgentStartRequest struct {
	Kind       string `json:"kind"`
	ID         string `json:"id"`
	ResetCount int    `json:"reset_count"`
	Image      string `json:"image"`
}

type AgentStartResponse struct {
	ContainerID   string `json:"container_id"`
	ContainerHost string `json:"container_host"`
}

type AgentExecRequest struct {
	Mode       string `json:"mode"`
	Script     string `json:"script"`
	Stdin      []byte `json:"stdin,omitempty"`
	TimeoutSec int    `json:"timeout_sec"`
}

type AgentExecCaptureRequest struct {
	Script   string `json:"script"`
	MaxBytes int    `json:"max_bytes"`
}

type AgentExecResponse struct {
	Stdout   []byte `json:"stdout"`
	Stderr   []byte `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

type AgentRunningResponse struct {
	Running bool `json:"running"`
}

type AgentStatsResponse struct {
	CPUPercent float64 `json:"cpu_percent"`
}

type AgentContainerInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type AgentErrorResponse struct {
	Error string `json:"error"`
}
