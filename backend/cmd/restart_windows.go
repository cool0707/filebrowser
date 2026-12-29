package cmd

import (
	"os"
	"os/exec"
)

func replaceProcess(executable string) error {
	command := exec.Command(executable, os.Args[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Start()
}
