//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || zos
// +build darwin dragonfly freebsd linux netbsd openbsd solaris zos

package termenv

import (
	"io"
	"testing"
)

type mapEnv map[string]string

func (e mapEnv) Environ() []string {
	env := make([]string, 0, len(e))
	for k, v := range e {
		env = append(env, k+"="+v)
	}
	return env
}

func (e mapEnv) Getenv(key string) string {
	return e[key]
}

func TestColorProfileTerminalDetection(t *testing.T) {
	tests := []struct {
		name string
		env  mapEnv
		want Profile
	}{
		{name: "foot", env: mapEnv{"TERM": "foot"}, want: TrueColor},
		{name: "foot-extra", env: mapEnv{"TERM": "foot-extra"}, want: TrueColor},
		{name: "alacritty-direct", env: mapEnv{"TERM": "alacritty-direct"}, want: TrueColor},
		{name: "xterm-direct", env: mapEnv{"TERM": "xterm-direct"}, want: TrueColor},
		{name: "st-256color", env: mapEnv{"TERM": "st-256color"}, want: TrueColor},
		{name: "vte-256color", env: mapEnv{"TERM": "vte-256color"}, want: TrueColor},
		{name: "iterm2", env: mapEnv{"TERM": "xterm-256color", "TERM_PROGRAM": "iTerm.app"}, want: TrueColor},
		{name: "vscode", env: mapEnv{"TERM": "xterm-256color", "TERM_PROGRAM": "vscode"}, want: TrueColor},
		{name: "wezterm", env: mapEnv{"TERM": "xterm-256color", "TERM_PROGRAM": "WezTerm"}, want: TrueColor},
		{name: "tmux truecolor", env: mapEnv{"TERM": "screen-256color", "TERM_PROGRAM": "tmux", "COLORTERM": "truecolor"}, want: TrueColor},
		{name: "xterm-256color", env: mapEnv{"TERM": "xterm-256color"}, want: ANSI256},
		{name: "apple terminal", env: mapEnv{"TERM": "xterm-256color", "TERM_PROGRAM": "Apple_Terminal"}, want: ANSI256},
		{name: "screen without tmux", env: mapEnv{"TERM": "screen-256color", "COLORTERM": "truecolor"}, want: ANSI256},
		{name: "xterm", env: mapEnv{"TERM": "xterm"}, want: ANSI},
		{name: "linux", env: mapEnv{"TERM": "linux"}, want: ANSI},
		{name: "dumb", env: mapEnv{"TERM": "dumb"}, want: Ascii},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := NewOutput(io.Discard, WithEnvironment(tt.env), WithTTY(true))
			if got := o.ColorProfile(); got != tt.want {
				t.Fatalf("ColorProfile() = %v, want %v", got, tt.want)
			}
		})
	}
}
