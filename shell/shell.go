package shell

import (
	"io"
	"os/exec"
	"strings"
)

type Shell struct {
	Name   string
	Stdin  string
	Stdout io.Writer
	Stderr io.Writer
}

func (s Shell) Execute(args ...string) error {
	cmd := exec.Command(s.Name, args...)

	cmd.Stdin = strings.NewReader(s.Stdin)
	cmd.Stdout = s.Stdout
	cmd.Stderr = s.Stderr

	return cmd.Run()
}
