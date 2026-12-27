package semstyle

import (
	"context"
	"testing"
)

func TestStyleCodeToANSI(t *testing.T) {
	RegisterTint("ansi-test", Palette{Red: "#ff5555", BrightRed: "#ff6e6e"})
	t.Cleanup(func() { UnregisterTint("ansi-test") })
	tinted := WithTint(context.Background(), "ansi-test")

	tests := []struct {
		name, code string
		ctx        context.Context
		want       string
	}{
		{"named color", "red", nil, "\x1b[31m"},
		{"named background", ":red", nil, "\x1b[41m"},
		{"bright color", "bright-red:bright-red", nil, "\x1b[91m\x1b[101m"},
		{"any case", "Red", nil, "\x1b[31m"},
		{"slot name", "base08:base08", nil, "\x1b[31m\x1b[41m"},
		{"slot without an ANSI color", "base01", nil, "\x1b[90m"},
		{"hex", "#00ff00:#0000ff", nil, "\x1b[38;2;0;255;0m\x1b[48;2;0;0;255m"},
		{"short hex", "#0f0", nil, "\x1b[38;2;0;255;0m"},
		{"color index", "202:235", nil, "\x1b[38;5;202m\x1b[48;5;235m"},
		{"W3C color name", "orange", nil, "\x1b[38;2;255;165;0m"},
		{"invalid colors", "nocolor:#nohex", nil, ""},
		{"a flag isn't a color", "B", nil, ""},
		{"colors and flag", "white:red:B", nil, "\x1b[37m\x1b[41m" + CodeBold},
		{"flags on and off", "::BuI", nil, CodeBold + CodeUnderlineOff + CodeItalic},
		{"attribute reset first", "::-B", nil, attributesOff + CodeBold},
		{"attribute reset alone", "::-", nil, attributesOff},
		{"H brightens names", "red:blue:H", nil, "\x1b[91m\x1b[104m"},
		{"H brightens slots", "base08:base0d:H", nil, "\x1b[91m\x1b[104m"},
		{"H leaves other colors", "bright-red:base09:H", nil, "\x1b[91m\x1b[101m"},
		{"reset", "-", nil, CodeReset},
		{"reset by name", "reset", nil, CodeReset},
		{"color resets", "-:-", nil, CodeFGReset + CodeBGReset},
		{"hard reset", "~", nil, CodeHardReset},
		{"hard color resets", "~:~", nil, CodeHardFGReset + CodeHardBGReset},
		{"tinted", "red", tinted, "\x1b[38;2;255;85;85m"},
		{"tinted and bright", "base08::H", tinted, "\x1b[38;2;255;110;110m"},
		{"tint without this color", "blue", tinted, "\x1b[34m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.ctx
			if ctx == nil {
				ctx = context.Background()
			}
			if got := styleCodeToANSI(ctx, tt.code); got != tt.want {
				t.Errorf("styleCodeToANSI(%q) = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
}

func TestStripANSI(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"plain", "plain › text", "plain › text"},
		{"colors", "\x1b[31;1;4mred\x1b[0m", "red"},
		{"leaves tags", "\x1b[31m{{|Notice|}}Hello{{[-]}}\x1b[0m", "{{|Notice|}}Hello{{[-]}}"},
		{"colon parameters", "\x1b[4:3mcurly\x1b[4:0m", "curly"},
		{"cursor save and restore", "a\x1b[sb\x1b[uc", "abc"},
		{"hyperlink ended by ST", "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"hyperlink ended by BEL", "\x1b]8;;https://example.com\x07link\x1b]8;;\x07", "link"},
		{"charset", "\x1b(Btext", "text"},
		{"device control", "\x1bPq#0;2;0;0;0\x1b\\image", "image"},
		{"one-character CSI", "\u009b31mred\u009b0m", "red"},
		{"keeps line breaks", "\x1b[1ma\r\n\tb\x1b[0m", "a\r\n\tb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StripANSI(tt.text); got != tt.want {
				t.Errorf("StripANSI(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
