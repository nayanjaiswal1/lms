package labs

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProvisionFailure(t *testing.T) {
	wrapped := fmt.Errorf("labs.Service.acquireSandbox: start container: %w", fmt.Errorf("pod x: %w: 0/1 nodes are available: 1 Insufficient cpu", ErrUnschedulable))
	reason, detail := provisionFailure(wrapped)
	require.Equal(t, EndReasonNoCapacity, reason)
	require.Equal(t, NoCapacityMessage, detail)

	reason, detail = provisionFailure(errors.New("image pull failed"))
	require.Equal(t, EndReasonProvisionFailed, reason)
	require.Equal(t, ProvisionFailedMessage, detail)
}
