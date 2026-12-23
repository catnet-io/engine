//go:build !unix && !windows

package discovery

import (
	"context"
	"time"
)

func socketPing(context.Context, string, time.Duration) (alive, supported bool) {
	return false, false
}
