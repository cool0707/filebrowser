//go:build !windows

package cmd

import (
	"os"
	"syscall"
)

// replaceProcess keeps the process id, so containers and service managers do not notice.
func replaceProcess(executable string) error {
	return syscall.Exec(executable, os.Args, os.Environ()) // #nosec G204 -- runs this program itself
}
