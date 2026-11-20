package labimages

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlatformMatchesBuildList(t *testing.T) {
	raw, err := os.ReadFile("../../../scripts/lib-lab-images.sh")
	require.NoError(t, err)
	var want []string
	for _, m := range regexp.MustCompile(`\|(mindforge/[a-z0-9-]+:[A-Za-z0-9._-]+)\|`).FindAllStringSubmatch(string(raw), -1) {
		want = append(want, m[1])
	}
	require.ElementsMatch(t, want, Platform)
	require.False(t, Allowed("mindforge/lab-k8s:latest"))
	require.False(t, Allowed("evil/miner:1"))
	require.True(t, Allowed("mindforge/lab-k8s:1.31"))
	require.False(t, AllowedForTenant("mindforge/lab-docker:27"))
	require.False(t, AllowedForTenant("mindforge/lab-docker-sysbox:27"))
	require.False(t, AllowedForTenant("mindforge/lab-docker-static:1"))
	require.True(t, AllowedForTenant("mindforge/lab-k8s:1.31"))
}
