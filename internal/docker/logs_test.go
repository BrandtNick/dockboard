package docker

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
)

func collect(t *testing.T, r io.Reader, tty bool) ([]LogLine, error) {
	t.Helper()
	out := make(chan LogLine, 100)
	err := readLogs(context.Background(), r, tty, out)
	close(out)
	var lines []LogLine
	for l := range out {
		lines = append(lines, l)
	}
	return lines, err
}

// frame writes one multiplexed chunk: an 8-byte header with the stream type
// and big-endian payload size, then the payload.
func frame(buf *bytes.Buffer, stream stdcopy.StdType, payload string) {
	header := make([]byte, 8)
	header[0] = byte(stream)
	binary.BigEndian.PutUint32(header[4:], uint32(len(payload)))
	buf.Write(header)
	buf.WriteString(payload)
}

func TestParseLogLine(t *testing.T) {
	l := parseLogLine("2026-12-12T21:05:03.123456789Z listening on :8080\r")
	want := time.Date(2026, 12, 12, 21, 5, 3, 123456789, time.UTC)
	if !l.Time.Equal(want) || l.Text != "listening on :8080" {
		t.Fatalf("got %+v", l)
	}
	if l := parseLogLine("no timestamp here"); !l.Time.IsZero() || l.Text != "no timestamp here" {
		t.Fatalf("got %+v", l)
	}
	if l := parseLogLine("2026-12-12T21:05:03Z"); l.Text != "2026-12-12T21:05:03Z" {
		t.Fatalf("timestamp with no message: %+v", l)
	}
}

func TestReadLogsDemultiplexesInOrder(t *testing.T) {
	var buf bytes.Buffer
	frame(&buf, stdcopy.Stdout, "2026-12-12T21:00:00Z one\n2026-12-12T21:00:01Z tw")
	frame(&buf, stdcopy.Stderr, "2026-12-12T21:00:02Z oops\n")
	frame(&buf, stdcopy.Stdout, "o\n")

	lines, err := collect(t, &buf, false)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want io.EOF", err)
	}
	want := []struct {
		text   string
		stderr bool
	}{{"one", false}, {"oops", true}, {"two", false}}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines %+v, want %d", len(lines), lines, len(want))
	}
	for i, w := range want {
		if lines[i].Text != w.text || lines[i].Stderr != w.stderr {
			t.Errorf("line %d = %+v, want %q stderr=%v", i, lines[i], w.text, w.stderr)
		}
	}
}

func TestReadLogsTTYAndTrailingPartialLine(t *testing.T) {
	lines, _ := collect(t, bytes.NewBufferString("2026-12-12T21:00:00Z a\nno newline at end"), true)
	if len(lines) != 2 || lines[0].Text != "a" || lines[1].Text != "no newline at end" || lines[1].Stderr {
		t.Fatalf("got %+v", lines)
	}
}

func TestReadLogsStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out := make(chan LogLine) // unbuffered and never read
	err := readLogs(ctx, bytes.NewBufferString("a\nb\n"), true, out)
	if err == nil || errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want a stop error", err)
	}
}
