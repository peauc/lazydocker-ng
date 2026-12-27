//go:build !unix

package ssh

func isNoSuchProcess(error) bool {
	return false
}
