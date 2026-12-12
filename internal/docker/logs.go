package docker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

type LogLine struct {
	Time   time.Time // zero if the daemon sent no timestamp
	Stderr bool
	Text   string
}

// Logs streams the last tail lines of a container's output and then follows
// new output until ctx is cancelled or the container stops. The error
// channel receives one value when the stream ends (io.EOF when the container
// stopped).
func (s sdkClient) Logs(ctx context.Context, id string, tail int) (<-chan LogLine, <-chan error) {
	out := make(chan LogLine)
	errc := make(chan error, 1)
	go func() {
		defer close(out)
		errc <- s.streamLogs(ctx, id, tail, out)
	}()
	return out, errc
}

func (s sdkClient) streamLogs(ctx context.Context, id string, tail int, out chan<- LogLine) error {
	insp, err := s.c.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return err
	}
	tty := insp.Container.Config != nil && insp.Container.Config.Tty

	rc, err := s.c.ContainerLogs(ctx, id, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: true,
		Tail:       strconv.Itoa(tail),
	})
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()

	err = readLogs(ctx, rc, tty, out)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// readLogs splits a log stream into lines. Without a TTY the stream is
// multiplexed and stdout and stderr are told apart; with one, everything is
// stdout. Lines keep their original order.
func readLogs(ctx context.Context, r io.Reader, tty bool, out chan<- LogLine) error {
	stdout := &lineWriter{ctx: ctx, out: out}
	stderr := &lineWriter{ctx: ctx, out: out, stderr: true}
	var err error
	if tty {
		_, err = io.Copy(stdout, r)
	} else {
		_, err = stdcopy.StdCopy(stdout, stderr, r)
	}
	stdout.flush()
	stderr.flush()
	if err == nil {
		err = io.EOF
	}
	return err
}

// lineWriter turns writes into LogLines, holding back a trailing partial line
// until its newline arrives.
type lineWriter struct {
	ctx    context.Context
	out    chan<- LogLine
	stderr bool
	buf    []byte
}

var errStopped = errors.New("log reader stopped")

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		line := string(w.buf[:i])
		w.buf = w.buf[i+1:]
		if !w.emit(line) {
			return 0, errStopped
		}
	}
}

func (w *lineWriter) flush() {
	if len(w.buf) > 0 {
		w.emit(string(w.buf))
		w.buf = nil
	}
}

func (w *lineWriter) emit(raw string) bool {
	l := parseLogLine(raw)
	l.Stderr = w.stderr
	select {
	case w.out <- l:
		return true
	case <-w.ctx.Done():
		return false
	}
}

// parseLogLine splits the RFC 3339 timestamp the daemon prefixes to each line
// when timestamps are requested.
func parseLogLine(raw string) LogLine {
	raw = strings.TrimSuffix(raw, "\r")
	if ts, text, ok := strings.Cut(raw, " "); ok {
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			return LogLine{Time: t, Text: text}
		}
	}
	return LogLine{Text: raw}
}
