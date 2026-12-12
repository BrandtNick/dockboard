package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ComposeUp runs `docker compose up -d` for the project, using the compose
// files and working directory recorded on its containers, so changed files
// are applied and stopped services come back.
func (s sdkClient) ComposeUp(ctx context.Context, c Compose) error {
	args, err := composeUpArgs(c)
	if err != nil {
		return err
	}
	return runCompose(ctx, c.WorkingDir, args)
}

// ComposeDown runs `docker compose down` for the project: it stops and
// removes its containers and networks. Volumes are kept.
func (s sdkClient) ComposeDown(ctx context.Context, project string) error {
	return runCompose(ctx, "", []string{"compose", "-p", project, "down"})
}

func composeUpArgs(c Compose) ([]string, error) {
	if len(c.ConfigFiles) == 0 {
		return nil, fmt.Errorf("no compose file is recorded for %s, so it cannot be brought up from here", c.Project)
	}
	args := []string{"compose", "-p", c.Project}
	for _, f := range c.ConfigFiles {
		args = append(args, "-f", f)
	}
	return append(args, "up", "-d"), nil
}

// runCompose runs the docker CLI and turns a failure into an error carrying
// its last line of output, which is where compose puts the reason.
func runCompose(ctx context.Context, dir string, args []string) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return errors.New("the docker CLI is needed for Compose actions but is not on PATH")
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		if line := lastLine(out.String()); line != "" {
			return errors.New(line)
		}
		return err
	}
	return nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
