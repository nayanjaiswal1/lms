package labs

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const portsExecTimeoutSec = 5

const portsRateLimitSeconds = 3

const ttydContainerPort = 7681

type LabPort struct {
	Port        int    `json:"port"`
	ProcessName string `json:"process_name,omitempty"`
}

type LabPortsData struct {
	Ports []LabPort `json:"ports"`
}

const portScanScript = `declare -A port_inode
while read -r sl local rem st txrx trtm retr uid timeout inode _; do
  [ "$st" = "0A" ] || continue
  ip=${local%%:*}
  [ -z "${ip//0/}" ] || continue
  port=$((16#${local##*:}))
  [ "$port" -gt 0 ] && port_inode[$port]=$inode
done < <(cat /proc/net/tcp /proc/net/tcp6 2>/dev/null)

declare -A inode_pid
for fd in /proc/[0-9]*/fd/*; do
  target=$(readlink "$fd" 2>/dev/null) || continue
  case "$target" in
    socket:\[*\])
      inode=${target#socket:[}
      inode=${inode%]}
      pid=${fd#/proc/}
      pid=${pid%%/*}
      inode_pid[$inode]=$pid
      ;;
  esac
done

for port in "${!port_inode[@]}"; do
  pid=${inode_pid[${port_inode[$port]}]:-}
  name=""
  [ -n "$pid" ] && name=$(cat "/proc/$pid/comm" 2>/dev/null)
  printf '%d\t%s\n' "$port" "$name"
done | sort -n`

func parseListeningPorts(raw string) []LabPort {
	seen := map[int]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		portField, name, _ := strings.Cut(line, "\t")
		port, err := strconv.Atoi(strings.TrimSpace(portField))
		if err != nil || port <= 0 || port > 65535 || port == ttydContainerPort {
			continue
		}
		name = strings.TrimSpace(name)
		if existing, ok := seen[port]; !ok || (existing == "" && name != "") {
			seen[port] = name
		}
	}
	ports := make([]LabPort, 0, len(seen))
	for port, name := range seen {
		ports = append(ports, LabPort{Port: port, ProcessName: name})
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Port < ports[j].Port })
	return ports
}

func (s *Service) ListPorts(ctx context.Context, sessionID, userID string) (*LabPortsData, error) {
	rateLimitKey := fmt.Sprintf("lab:ports:rate:%s", sessionID)
	if err := s.acquireCooldown(ctx, rateLimitKey, portsRateLimitSeconds*time.Second, "labs.Service.ListPorts"); err != nil {
		return nil, fmt.Errorf("labs.ListPorts: %w", err)
	}

	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.ListPorts: %w", err)
	}

	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, portScanScript, portsExecTimeoutSec)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ListPorts: exec: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("labs.Service.ListPorts: scan failed: %s", stderr)
	}
	return &LabPortsData{Ports: parseListeningPorts(stdout)}, nil
}
