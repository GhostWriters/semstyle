package semstyle

import (
	"context"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// flagCodes maps each text attribute flag to its ANSI code. H isn't here: it brightens
// the colors instead (see brightVariant).
var flagCodes = map[rune]string{
	'B': CodeBold, 'b': CodeBoldOff,
	'D': CodeDim, 'd': CodeDimOff,
	'U': CodeUnderline, 'u': CodeUnderlineOff,
	'L': CodeBlink, 'l': CodeBlinkOff,
	'R': CodeReverse, 'r': CodeReverseOff,
	'I': CodeItalic, 'i': CodeItalicOff,
	'S': CodeStrikethrough, 's': CodeStrikethroughOff,
}

// attributesOff turns every text attribute off, leaving the colors alone.
const attributesOff = CodeBoldOff + CodeItalicOff + CodeUnderlineOff + CodeBlinkOff + CodeReverseOff + CodeStrikethroughOff

// styleCodeToANSI returns the ANSI codes for a raw fg:bg:flags style code. A color a tint
// can set takes the value ctx's tint gives it (see WithTint).
func styleCodeToANSI(ctx context.Context, styleCode string) string {
	switch styleCode {
	case "-":
		return CodeReset
	case "~":
		return CodeHardReset
	}

	fg, rest, _ := strings.Cut(styleCode, ":")
	bg, rest, _ := strings.Cut(rest, ":")
	flags, _, _ := strings.Cut(rest, ":")
	flags, resetFirst := strings.CutPrefix(flags, "-")
	bright := strings.ContainsRune(flags, 'H')

	var codes strings.Builder
	if resetFirst {
		codes.WriteString(attributesOff)
	}
	codes.WriteString(colorFieldToANSI(ctx, fg, false, bright))
	codes.WriteString(colorFieldToANSI(ctx, bg, true, bright))
	for _, flag := range flags {
		codes.WriteString(flagCodes[flag])
	}
	return codes.String()
}

// colorFieldToANSI returns the ANSI code for one color field of a style code: the
// background's when bg is true, else the foreground's. "" for an empty or unknown color.
func colorFieldToANSI(ctx context.Context, field string, bg, bright bool) string {
	name := strings.ToLower(field)
	switch name {
	case "":
		return ""
	case "~":
		if bg {
			return CodeHardBGReset
		}
		return CodeHardFGReset
	case "-":
		if bg {
			return CodeBGReset
		}
		return CodeFGReset
	case "reset":
		return CodeReset
	}
	if bright {
		name = brightVariant(name)
	}
	return colorSequence(ToColorCtx(ctx, name), bg)
}

// colorSequence returns the ANSI sequence setting c as the foreground color, or as the
// background color when bg is true; "" for an invalid color. The color is always written
// in full: converting it to what the terminal supports is up to whatever writes the
// output.
func colorSequence(c color.Color, bg bool) string {
	if _, invalid := c.(lipgloss.NoColor); invalid {
		return ""
	}
	if bg {
		return ansi.Style{}.BackgroundColor(c).String()
	}
	return ansi.Style{}.ForegroundColor(c).String()
}

// brightVariant returns the bright form of name (already lowercased) when it's one of the
// 8 normal ANSI colors, by name or by base16 slot, else name itself.
func brightVariant(name string) string {
	if _, standIn := slotANSIFallback[name]; standIn {
		return name
	}
	idx, ok := ansiColorIndex[name]
	if !ok {
		return name
	}
	if n, _ := strconv.Atoi(idx); n < len(BasicColors) {
		return "bright-" + BasicColors[n]
	}
	return name
}

// StripANSI removes all ANSI escape sequences from text, terminal hyperlinks (OSC 8) and
// sequences starting with the single character U+009B included.
func StripANSI(text string) string {
	text = strings.ReplaceAll(text, "\u009b", "\x1b[")
	if !strings.Contains(text, "\x1b") {
		return text
	}
	return ansi.Strip(text)
}
