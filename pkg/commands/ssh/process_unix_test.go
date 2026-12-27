//go:build unix

package ssh

import (
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTunneledDockerHostCloseIgnoresNoSuchProcess(t *testing.T) {
	host := &tunneledDockerHost{
		oSCommand: &fakeCmdKiller{err: syscall.ESRCH},
		cmd:        &exec.Cmd{},
	}
	assert.NoError(t, host.Close())
}
