//go:build !openbsd

package token

import "github.com/shirou/gopsutil/v4/process"

// processStartTime returns the start time of p in milliseconds since the epoch.
func processStartTime(p *process.Process) (int64, error) {
	return p.CreateTime()
}
