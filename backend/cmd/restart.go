package cmd

import "os"

// A server that systemd starts through a socket cannot open the port itself.
var socketActivated = os.Getenv("LISTEN_FDS") != ""

// restartProcess starts the program again with the same arguments. It only returns on errors
// and when systemd starts the next one.
func restartProcess() error {
	if socketActivated {
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return replaceProcess(executable)
}
