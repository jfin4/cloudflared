package token

import (
	"os"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/process"
	"github.com/stretchr/testify/require"
)

func TestProcessStartTime(t *testing.T) {
	t.Parallel()

	p, err := process.NewProcess(int32(os.Getpid())) // nolint: gosec
	require.NoError(t, err)

	started, err := processStartTime(p)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), time.UnixMilli(started), 10*time.Minute)
}
