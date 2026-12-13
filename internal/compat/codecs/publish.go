//go:build codecmatrix

package codecs

import (
	"bytes"
	"os/exec"
)

// publisher is one running ffmpeg. done receives its exit status once, after Wait.
type publisher struct {
	cmd    *exec.Cmd
	stderr *bytes.Buffer
	done   chan error
}

// startPublisher runs ffmpeg with args in the background.
func startPublisher(args []string) (*publisher, error) {
	cmd := exec.Command("ffmpeg", args...)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return &publisher{cmd: cmd, stderr: stderr, done: done}, nil
}

// kill stops ffmpeg; it is a no-op once ffmpeg has exited.
func (p *publisher) kill() {
	_ = p.cmd.Process.Kill()
}

// reason summarises ffmpeg's stderr. Call it only after done has delivered.
func (p *publisher) reason() string {
	return summariseStderr(p.stderr.String())
}
