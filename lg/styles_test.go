package semlg

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/GhostWriters/semstyle"
	semtheme "github.com/GhostWriters/semstyle/theme"
)

func TestCodeToFlags(t *testing.T) {
	tests := []struct {
		code string
		want StyleFlags
	}{
		{"red:blue", StyleFlags{}},
		{"red:blue:BU", StyleFlags{Bold: true, Underline: true}},
		{"::-DI", StyleFlags{Dim: true, Italic: true}},
		{"::BLRSb", StyleFlags{Blink: true, Reverse: true, Strikethrough: true}},
		{"red::H", StyleFlags{HighIntensity: true}},
	}
	for _, tt := range tests {
		if got := CodeToFlags(tt.code); got != tt.want {
			t.Errorf("CodeToFlags(%q) = %+v, want %+v", tt.code, got, tt.want)
		}
	}
}

// TestAttributeReset verifies a leading "-" in the flags clears the base style's
// attributes first, applied directly and through a theme's reference to another style.
func TestAttributeReset(t *testing.T) {
	blank := lipgloss.NewStyle()
	base := blank.Bold(true).Reverse(true)

	resolved, err := semtheme.ResolveValue("{{|Title:::-D|}}", map[string]string{"Title": "{{[::BR]}}"},
		map[string]bool{}, SemanticPrefix, SemanticSuffix, DirectPrefix, DirectSuffix)
	if err != nil {
		t.Fatal(err)
	}
	st := semstyle.New()
	st.SetThemeMap(map[string]string{"TitleDisabled": resolved})

	for name, got := range map[string]lipgloss.Style{
		"CodeToStyle": CodeToStyle("::-D", base, blank),
		"ToStyle":     ToStyle(st, "{{|TitleDisabled|}}", base, blank),
	} {
		if got.GetBold() || got.GetReverse() || !got.GetFaint() {
			t.Errorf("%s: bold %v, reverse %v, dim %v; want only dim", name, got.GetBold(), got.GetReverse(), got.GetFaint())
		}
	}
}

// TestToStyleHyperlinkTag verifies a tag with a URL field still gives its style.
func TestToStyleHyperlinkTag(t *testing.T) {
	blank := lipgloss.NewStyle()
	got := ToStyle(semstyle.New(), "{{[red::B:https://example.com]}}", blank, blank)
	if !got.GetBold() || got.GetForeground() != lipgloss.Color("1") {
		t.Errorf("bold %v, foreground %v; want bold red", got.GetBold(), got.GetForeground())
	}
}

// TestMaintainBackgroundIgnoresLayout verifies a parent style's padding, size and border
// don't end up in the text.
func TestMaintainBackgroundIgnoresLayout(t *testing.T) {
	parent := lipgloss.NewStyle().Background(lipgloss.Color("4")).
		Padding(1, 2).Width(20).Height(3).Align(lipgloss.Center).Border(lipgloss.NormalBorder())
	got := MaintainBackground("a\x1b[0mb", parent)
	if want := CodeBlueBg + "a" + CodeReset + CodeBlueBg + "b"; got != want {
		t.Errorf("MaintainBackground = %q, want %q", got, want)
	}
}
