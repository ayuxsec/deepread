package cli

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

type Cli struct {
	ctx     context.Context
	path    string
	args    []string
	timeout int
}

func (c *Cli) RunCommand() ([]byte, error) {
	ctx, cancel := context.WithTimeout(c.ctx, time.Duration(c.timeout))
	defer cancel()

	var stdout bytes.Buffer

	cmd := exec.CommandContext(ctx, c.path, c.args...)
	cmd.Cancel = func() error {
		return cmd.Process.Signal(os.Interrupt)
	}
	cmd.Stdout = &stdout // give adress of stdout to cmd.Stdout

	log.Printf("Running command: %s", cmd.String())
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to run command %s: %v", c.path, err)
	}

	return stdout.Bytes(), nil
}
