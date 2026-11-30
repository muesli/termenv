//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || zos
// +build darwin dragonfly freebsd linux netbsd openbsd solaris zos

package termenv

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestTermStatusReportSkipsWriteOnlyOutput(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	path := filepath.Join(t.TempDir(), "terminal")
	writer, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	out := NewOutput(writer, WithUnsafe(), WithProfile(TrueColor))
	if _, err := out.termStatusReport(11); err == nil {
		t.Fatal("termStatusReport succeeded with write-only output")
	}
	requests, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 0 {
		t.Fatalf("write-only output received terminal queries: %q", requests)
	}
}

func TestTermStatusReportPreservesNonblockingOutput(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	reader, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer output.Close()
	conn, err := output.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	nonblocking := func() bool {
		t.Helper()
		var flags int
		var flagsErr error
		if err := conn.Control(func(fd uintptr) {
			flags, flagsErr = unix.FcntlInt(fd, unix.F_GETFL, 0)
		}); err != nil {
			t.Fatal(err)
		}
		if flagsErr != nil {
			t.Fatal(flagsErr)
		}
		return flags&unix.O_NONBLOCK != 0
	}
	if !nonblocking() {
		t.Skip("the pipe was opened in blocking mode")
	}

	out := NewOutput(output, WithUnsafe(), WithProfile(TrueColor))
	if _, err := out.termStatusReport(11); err == nil {
		t.Fatal("termStatusReport succeeded with write-only output")
	}
	if !nonblocking() {
		t.Fatal("termStatusReport switched the descriptor to blocking mode")
	}
}
