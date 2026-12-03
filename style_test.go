package termenv

import (
	"testing"
)

func TestNestedStyle(t *testing.T) {
	red := String("colorful").Foreground(ANSIRed).String()
	underlined := String("underlined").Underline().String()
	middle := String("middle", red, "again").Underline().String()

	tests := []struct {
		name  string
		style Style
		want  string
	}{
		{
			name:  "restore outer foreground after a nested foreground",
			style: String("Hello", red, "world").Foreground(ANSIBlue),
			want:  "\x1b[34mHello \x1b[31mcolorful\x1b[0m\x1b[34m world\x1b[0m",
		},
		{
			name:  "restore all outer properties after each nested style",
			style: String(red, underlined, "tail").Foreground(ANSIBlue).Background(ANSIWhite).Bold(),
			want: "\x1b[34;47;1m\x1b[31mcolorful\x1b[0m\x1b[34;47;1m " +
				"\x1b[4munderlined\x1b[0m\x1b[34;47;1m tail\x1b[0m",
		},
		{
			name:  "preserve trailing nested resets",
			style: String("Hello", red).Foreground(ANSIBlue),
			want:  "\x1b[34mHello \x1b[31mcolorful\x1b[0m\x1b[0m",
		},
		{
			name:  "restore all active levels in order",
			style: String("before", middle, "after").Bold(),
			want: "\x1b[1mbefore \x1b[4mmiddle \x1b[31mcolorful\x1b[0m\x1b[1m\x1b[4m again" +
				"\x1b[0m\x1b[1m after\x1b[0m",
		},
		{
			name:  "single style",
			style: String("plain").Foreground(ANSIBlue),
			want:  "\x1b[34mplain\x1b[0m",
		},
		{
			name:  "ASCII output",
			style: Ascii.String("plain").Foreground(ANSIBlue),
			want:  "plain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.style.String(); got != tt.want {
				t.Errorf("Style.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStyleWidth(t *testing.T) {
	s := String("Hello World")
	if s.Width() != 11 {
		t.Errorf("Expected width of 11, got %d", s.Width())
	}

	s = s.Bold()
	if s.Width() != 11 {
		t.Errorf("Expected width of 11, got %d", s.Width())
	}

	s = s.Italic()
	if s.Width() != 11 {
		t.Errorf("Expected width of 11, got %d", s.Width())
	}

	s = s.Foreground(TrueColor.Color("#abcdef"))
	s = s.Background(TrueColor.Color("69"))
	if s.Width() != 11 {
		t.Errorf("Expected width of 11, got %d", s.Width())
	}
}
