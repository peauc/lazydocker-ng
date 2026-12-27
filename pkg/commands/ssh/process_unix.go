//go:build unix

package ssh

import (
	"errors"
	"syscall"
)

// isNoSuchProcess reports whether err means the process exited before the
// signal was delivered. syscall.Kill returns ESRCH for a process group that
// no longer exists, while os.Process.Kill reports os.ErrProcessDone.
func isNoSuchProcess(err error) bool {
	return errors.Is(err, syscall.ESRCH)
}
