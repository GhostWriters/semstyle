package semtheme

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/GhostWriters/semstyle"
)

func TestResolveColors(t *testing.T) {
	semstyle.RegisterConsoleTag("ParseNotice", "{{[green]}}")
	semstyle.RegisterConsoleTag("ParseStamp", "{{[-]}}{{[gray::D]}}")
	t.Cleanup(func() {
		semstyle.UnregisterColor("ParseNotice")
		semstyle.UnregisterColor("ParseStamp")
	})

	tests := []struct {
		name      string
		fallbacks map[string]string
		data      string
		want      map[string]string
	}{
		{"palette, one color naming another", nil,
			"[palette]\naccent = \"$main\"\nmain = \"#7aa2f7\"\n[styles]\nTitle = \"{{[$accent:black:B]}}\"\n",
			map[string]string{"Title": "#7aa2f7:black:B"}},
		{"another style", nil,
			"[styles]\nTitle = \"{{[blue::B]}}\"\nNotice = \"{{|Title|}}\"\n",
			map[string]string{"Title": "blue::B", "Notice": "blue::B"}},
		{"another style, in other case", nil,
			"[styles]\nTitle = \"{{[blue::B]}}\"\nNotice = \"{{|title|}}\"\n",
			map[string]string{"Title": "blue::B", "Notice": "blue::B"}},
		{"another style with overrides", nil,
			"[styles]\nTitle = \"{{[blue:white:B]}}\"\nNotice = \"{{|Title:red::-U|}}\"\n",
			map[string]string{"Title": "blue:white:B", "Notice": "red:white:-U"}},
		{"another style, then its own flag", nil,
			"[styles]\nTitle = \"{{[red:blue:B]}}\"\nNotice = \"{{|Title|}}{{[::U]}}\"\n",
			map[string]string{"Title": "red:blue:B", "Notice": "red:blue:BU"}},
		{"another style, then its own background", nil,
			"[styles]\nTitle = \"{{[red:blue:B]}}\"\nNotice = \"{{|Title|}}{{[:green]}}\"\n",
			map[string]string{"Title": "red:blue:B", "Notice": "red:green:B"}},
		{"another style with one more flag", nil,
			"[styles]\nTitle = \"{{[red:blue:B]}}\"\nNotice = \"{{|Title:::U|}}\"\n",
			map[string]string{"Title": "red:blue:B", "Notice": "red:blue:BU"}},
		{"another style without its colors", nil,
			"[styles]\nTitle = \"{{[red:blue:B]}}\"\nNotice = \"{{|Title:-:-:-R|}}\"\n",
			map[string]string{"Title": "red:blue:B", "Notice": "-:-:-R"}},
		{"console tag", nil,
			"[styles]\nTitle = \"{{|ParseNotice::black|}}\"\n",
			map[string]string{"Title": "green:black:"}},
		{"console tag made of several tags", nil,
			"[styles]\nTitle = \"{{|ParseStamp|}}\"\n",
			map[string]string{"Title": "gray:-:-D"}},
		{"own name in other case is the console tag", nil,
			"[styles]\nParseNotice = \"{{|parsenotice::black|}}\"\n",
			map[string]string{"ParseNotice": "green:black:"}},
		{"fallback rule", map[string]string{"PanelBorder": "Helpline"},
			"[styles]\nHelpline = \"{{[black:cyan:-]}}\"\nPanelTitle = \"{{|PanelBorder|}}\"\n",
			map[string]string{"Helpline": "black:cyan:", "PanelTitle": "black:cyan:"}},
		{"two fallback rules in a row", map[string]string{"PanelBorder": "Helpline", "Helpline": "StatusBar"},
			"[styles]\nStatusBar = \"{{[white:black:-]}}\"\nPanelTitle = \"{{|PanelBorder|}}\"\n",
			map[string]string{"StatusBar": "white:black:", "PanelTitle": "white:black:"}},
		{"fallback rule to a style naming a console tag", map[string]string{"PanelBorder": "Helpline"},
			"[styles]\nHelpline = \"{{|ParseNotice|}}\"\nPanelTitle = \"{{|PanelBorder|}}\"\n",
			map[string]string{"Helpline": "green::", "PanelTitle": "green::"}},
		{"hard reset covers both colors", nil,
			"[styles]\nItem = \"{{[~]}}\"\n",
			map[string]string{"Item": "~:~:"}},
		{"the file's own delimiters", nil,
			"[syntax]\nsemantic_prefix = \"<\"\nsemantic_suffix = \">\"\ndirect_prefix = \"[\"\ndirect_suffix = \"]\"\n[styles]\nTitle = \"[blue::B]\"\nNotice = \"<Title>\"\nStamp = \"<ParseStamp>\"\n",
			map[string]string{"Title": "blue::B", "Notice": "blue::B", "Stamp": "gray:-:-D"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer semstyle.ClearFallbacks()
			for name, candidate := range tt.fallbacks {
				semstyle.RegisterFallback(name, true, candidate)
			}
			tf, err := Parse([]byte(tt.data))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			var got map[string]string
			done := make(chan struct{})
			go func() {
				defer close(done)
				got, err = ResolveColors(tf)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("ResolveColors hangs")
			}
			if err != nil {
				t.Fatalf("ResolveColors: %v", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("ResolveColors = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveColorsCircular(t *testing.T) {
	for _, styles := range []map[string]string{
		{"Title": "{{|Title|}}"},
		{"Title": "{{|Notice|}}", "Notice": "{{|Title|}}"},
	} {
		if got, err := ResolveColors(ThemeFile{Styles: styles}); err == nil || !strings.Contains(err.Error(), "circular reference") {
			t.Errorf("ResolveColors(%v) = %v, %v; want a circular reference error", styles, got, err)
		}
	}
}

func TestRegisterInto(t *testing.T) {
	t.Cleanup(func() { semstyle.UnregisterPrefix("RegisterTest") })
	defaults, err := RegisterInto([]byte("[defaults]\nshadow = true\n[styles]\nTitle = \"{{[blue::B]}}\"\n"), "RegisterTest")
	if err != nil {
		t.Fatal(err)
	}
	if defaults["shadow"] != true {
		t.Errorf("defaults = %v, want shadow = true", defaults)
	}
	if got, want := semstyle.ToTags("{{|title|}}", PrefixTag("RegisterTest", "")), "{{[blue::B]}}"; got != want {
		t.Errorf("ToTags with the prefix = %q, want %q", got, want)
	}
}
