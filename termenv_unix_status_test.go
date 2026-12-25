//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || zos
// +build darwin dragonfly freebsd linux netbsd openbsd solaris zos

package termenv

import (
	"bytes"
	"strings"
	"testing"
)

type statusTestEnv map[string]string

func (e statusTestEnv) Environ() []string {
	env := make([]string, 0, len(e))
	for key, value := range e {
		env = append(env, key+"="+value)
	}
	return env
}

func (e statusTestEnv) Getenv(key string) string {
	return e[key]
}

type scriptedTerminal struct {
	input  strings.Reader
	output bytes.Buffer
}

func (t *scriptedTerminal) Read(p []byte) (int, error) {
	return t.input.Read(p)
}

func (t *scriptedTerminal) Write(p []byte) (int, error) {
	return t.output.Write(p)
}

func (t *scriptedTerminal) Fd() uintptr {
	return 0
}

func TestTermStatusReportMultiplexer(t *testing.T) {
	const (
		backgroundReply = "\x1b]11;rgb:fbfb/f8f8/efef\x07"
		cursorReply     = "\x1b[1;1R"
		queries         = OSC + "11;?" + ST + CSI + "6n"
	)

	tests := []struct {
		name       string
		env        statusTestEnv
		replies    string
		wantReport string
		wantQuery  bool
		wantErr    bool
	}{
		{
			name:       "tmux",
			env:        statusTestEnv{"TERM": "tmux-256color"},
			replies:    backgroundReply + cursorReply,
			wantReport: backgroundReply,
			wantQuery:  true,
		},
		{
			name:       "tmux with screen term",
			env:        statusTestEnv{"TERM": "screen-256color", "TMUX": "/tmp/tmux-501/default,1,0"},
			replies:    backgroundReply + cursorReply,
			wantReport: backgroundReply,
			wantQuery:  true,
		},
		{
			name:      "tmux without OSC reply",
			env:       statusTestEnv{"TERM": "tmux-256color"},
			replies:   cursorReply,
			wantQuery: true,
			wantErr:   true,
		},
		{
			name:    "screen",
			env:     statusTestEnv{"TERM": "screen-256color"},
			wantErr: true,
		},
		{
			name:    "dumb",
			env:     statusTestEnv{"TERM": "dumb"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			terminal := &scriptedTerminal{input: *strings.NewReader(test.replies)}
			out := NewOutput(terminal, WithEnvironment(test.env), WithUnsafe())

			report, err := out.termStatusReport(11)
			if test.wantErr != (err != nil) {
				t.Fatalf("termStatusReport error = %v, wantErr %t", err, test.wantErr)
			}
			if report != test.wantReport {
				t.Fatalf("termStatusReport report = %q, want %q", report, test.wantReport)
			}

			query := terminal.output.String()
			if test.wantQuery && query != queries {
				t.Fatalf("terminal queries = %q, want %q", query, queries)
			}
			if !test.wantQuery && query != "" {
				t.Fatalf("unexpected terminal queries: %q", query)
			}
		})
	}
}

func TestHasDarkBackgroundInTmux(t *testing.T) {
	const (
		backgroundReply = "\x1b]11;rgb:fbfb/f8f8/efef\x07"
		cursorReply     = "\x1b[1;1R"
	)
	terminal := &scriptedTerminal{input: *strings.NewReader(backgroundReply + cursorReply)}
	out := NewOutput(terminal, WithEnvironment(statusTestEnv{"TERM": "tmux-256color"}), WithUnsafe())
	if out.HasDarkBackground() {
		t.Fatal("expected a light tmux background to report as light")
	}
}
