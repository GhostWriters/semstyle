package semstyle

import (
	"context"
	"strings"
	"testing"
)

func TestSetRenderPolicy(t *testing.T) {
	yes, no := func() bool { return true }, func() bool { return false }
	const tagged = "{{[red]}}text{{[-]}}"
	rendered := CodeRed + "text" + CodeReset

	tests := []struct {
		name        string
		own, shared func() bool
		want        string
	}{
		{"none", nil, nil, rendered},
		{"own strips", no, nil, "text"},
		{"shared strips", nil, no, "text"},
		{"own wins over shared", yes, no, rendered},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			RenderPolicy = tt.shared
			defer func() { RenderPolicy = nil }()
			st := New()
			st.SetRenderPolicy(tt.own)
			if got := st.ToANSI(tagged); got != tt.want {
				t.Errorf("ToANSI = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestSetThemeMap verifies the map's names work in any case, as registered tags do, and
// that the Styler keeps its own copy.
func TestSetThemeMap(t *testing.T) {
	st := New()
	styles := map[string]string{"TitleBar": "cyan::B"}
	st.SetThemeMap(styles)
	styles["TitleBar"] = "red"

	if got, want := st.ToTags("{{|titlebar|}}", ""), "{{[cyan::B]}}"; got != want {
		t.Errorf("ToTags = %q, want %q", got, want)
	}
}

// TestInlineHyperlinkUsesContextTint verifies a link's own style takes the context's tint,
// like the text around it.
func TestInlineHyperlinkUsesContextTint(t *testing.T) {
	RegisterTint("link-test", Palette{Cyan: "#8be9fd"})
	t.Cleanup(func() { UnregisterTint("link-test") })
	ctx := WithTint(context.Background(), "link-test")
	st := New()
	st.RegisterConsoleTag("App", "{{[cyan]}}")

	for _, tagged := range []string{
		"{{[cyan:::https://example.com]}}text{{[-]}}",
		"{{|App::::https://example.com|}}text{{[-]}}",
	} {
		if got := st.ToANSICtx(ctx, tagged); !strings.Contains(got, "\x1b[38;2;139;233;253mtext") {
			t.Errorf("ToANSICtx(%q) = %q, want the tint's cyan", tagged, got)
		}
	}
}
