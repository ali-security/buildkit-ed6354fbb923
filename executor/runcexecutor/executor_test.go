//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	w := &runcExecutor{
		root:    t.TempDir(),
		running: make(map[string]chan error),
	}
	for _, id := range []string{"..", "../escape", "../../../../tmp/escape", "a/b", "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.Error(t, err, "id %q", id)
		require.Contains(t, err.Error(), "invalid container id")
	}
}
