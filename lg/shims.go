package semlg

// shims.go re-exports the semstyle public API so callers only need to import
// semstyle/lg rather than both semstyle and semstyle/lg. The hook variables
// (RenderPolicy, HyperlinkModeFunc, HyperlinkEligibleFunc) are the exception:
// a copy of a variable here would do nothing, so set those on semstyle itself.

import (
	"context"
	"image/color"
	"regexp"

	"github.com/GhostWriters/semstyle"
	"github.com/charmbracelet/colorprofile"
	tcellColor "github.com/gdamore/tcell/v3/color"
)

// -- Types --

type Styler = semstyle.Styler

// -- Default instance --

var Default = semstyle.Default

// -- Constants: reset --

const (
	CodeReset       = semstyle.CodeReset
	CodeFGReset     = semstyle.CodeFGReset
	CodeBGReset     = semstyle.CodeBGReset
	CodeHardReset   = semstyle.CodeHardReset
	CodeHardFGReset = semstyle.CodeHardFGReset
	CodeHardBGReset = semstyle.CodeHardBGReset
)

// -- Constants: modifiers --

const (
	CodeBold          = semstyle.CodeBold
	CodeDim           = semstyle.CodeDim
	CodeUnderline     = semstyle.CodeUnderline
	CodeBlink         = semstyle.CodeBlink
	CodeReverse       = semstyle.CodeReverse
	CodeItalic        = semstyle.CodeItalic
	CodeStrikethrough = semstyle.CodeStrikethrough

	CodeBoldOff          = semstyle.CodeBoldOff
	CodeDimOff           = semstyle.CodeDimOff
	CodeUnderlineOff     = semstyle.CodeUnderlineOff
	CodeBlinkOff         = semstyle.CodeBlinkOff
	CodeReverseOff       = semstyle.CodeReverseOff
	CodeItalicOff        = semstyle.CodeItalicOff
	CodeStrikethroughOff = semstyle.CodeStrikethroughOff
)

// -- Constants: foreground colors --

const (
	CodeBlack   = semstyle.CodeBlack
	CodeRed     = semstyle.CodeRed
	CodeGreen   = semstyle.CodeGreen
	CodeYellow  = semstyle.CodeYellow
	CodeBlue    = semstyle.CodeBlue
	CodeMagenta = semstyle.CodeMagenta
	CodeCyan    = semstyle.CodeCyan
	CodeWhite   = semstyle.CodeWhite

	CodeBrightBlack   = semstyle.CodeBrightBlack
	CodeBrightRed     = semstyle.CodeBrightRed
	CodeBrightGreen   = semstyle.CodeBrightGreen
	CodeBrightYellow  = semstyle.CodeBrightYellow
	CodeBrightBlue    = semstyle.CodeBrightBlue
	CodeBrightMagenta = semstyle.CodeBrightMagenta
	CodeBrightCyan    = semstyle.CodeBrightCyan
	CodeBrightWhite   = semstyle.CodeBrightWhite
)

// -- Constants: background colors --

const (
	CodeBlackBg   = semstyle.CodeBlackBg
	CodeRedBg     = semstyle.CodeRedBg
	CodeGreenBg   = semstyle.CodeGreenBg
	CodeYellowBg  = semstyle.CodeYellowBg
	CodeBlueBg    = semstyle.CodeBlueBg
	CodeMagentaBg = semstyle.CodeMagentaBg
	CodeCyanBg    = semstyle.CodeCyanBg
	CodeWhiteBg   = semstyle.CodeWhiteBg

	CodeBrightBlackBg   = semstyle.CodeBrightBlackBg
	CodeBrightRedBg     = semstyle.CodeBrightRedBg
	CodeBrightGreenBg   = semstyle.CodeBrightGreenBg
	CodeBrightYellowBg  = semstyle.CodeBrightYellowBg
	CodeBrightBlueBg    = semstyle.CodeBrightBlueBg
	CodeBrightMagentaBg = semstyle.CodeBrightMagentaBg
	CodeBrightCyanBg    = semstyle.CodeBrightCyanBg
	CodeBrightWhiteBg   = semstyle.CodeBrightWhiteBg
)

// -- Delimiter vars -- kept in sync with semstyle via SetDelimiters below.
// Read these for the current default delimiter values.

var (
	SemanticPrefix string
	SemanticSuffix string
	DirectPrefix   string
	DirectSuffix   string
)

func init() {
	SemanticPrefix = semstyle.SemanticPrefix
	SemanticSuffix = semstyle.SemanticSuffix
	DirectPrefix = semstyle.DirectPrefix
	DirectSuffix = semstyle.DirectSuffix
}

// -- Render policy --

func SetRenderPolicy(fn func() bool) { semstyle.SetRenderPolicy(fn) }

// -- Core rendering --

func ToANSI(s string, prefix ...string) string { return semstyle.ToANSI(s, prefix...) }
func ToANSICtx(ctx context.Context, s string, prefix ...string) string {
	return semstyle.ToANSICtx(ctx, s, prefix...)
}
func SprintfCtx(ctx context.Context, format string, a ...any) string {
	return semstyle.SprintfCtx(ctx, format, a...)
}

// -- Tinting --

type Palette = semstyle.Palette

func RegisterTint(key string, p Palette) { semstyle.RegisterTint(key, p) }
func UnregisterTint(key string)          { semstyle.UnregisterTint(key) }
func SetActiveTint(key string)           { semstyle.SetActiveTint(key) }
func ActiveTintKey() string              { return semstyle.ActiveTintKey() }
func RunWithTint(key string, fn func())  { semstyle.RunWithTint(key, fn) }
func BeginTint(key string) func()        { return semstyle.BeginTint(key) }
func RunWithRenderScope(tintKey, themePrefix string, fn func()) {
	semstyle.RunWithRenderScope(tintKey, themePrefix, fn)
}
func BeginRenderScope(tintKey, themePrefix string) func() {
	return semstyle.BeginRenderScope(tintKey, themePrefix)
}
func SetActiveThemePrefix(prefix string) { semstyle.SetActiveThemePrefix(prefix) }
func ActiveThemePrefix() string          { return semstyle.ActiveThemePrefix() }
func WithTint(ctx context.Context, key string) context.Context {
	return semstyle.WithTint(ctx, key)
}
func ReleaseTintKey(key string)                { semstyle.ReleaseTintKey(key) }
func SetDeferTints(on bool)                    { semstyle.SetDeferTints(on) }
func DeferTints() bool                         { return semstyle.DeferTints() }
func ResolveTints(s, defaultKey string) string { return semstyle.ResolveTints(s, defaultKey) }
func ResolveColor(c color.Color) color.Color   { return semstyle.ResolveColor(c) }
func ResolveColorWithDefault(c color.Color, defaultKey string) color.Color {
	return semstyle.ResolveColorWithDefault(c, defaultKey)
}
func BrightPlaceholder(c color.Color) (color.Color, bool) { return semstyle.BrightPlaceholder(c) }
func ToTags(s string, prefix ...string) string            { return semstyle.ToTags(s, prefix...) }
func ToPlain(s string) string                             { return semstyle.ToPlain(s) }
func StripTags(s string) string                           { return semstyle.StripTags(s) }
func StripANSI(s string) string                           { return semstyle.StripANSI(s) }
func StripDelimiters(s string) string                     { return semstyle.StripDelimiters(s) }
func Sprintf(format string, a ...any) string              { return semstyle.Sprintf(format, a...) }
func ExpandTagsWithMap(text string, styleMap map[string]string, stripUnresolvable bool, prefix string) string {
	return semstyle.ExpandTagsWithMap(text, styleMap, stripUnresolvable, prefix)
}

// -- Tag wrapping --

func WrapSemantic(name string) string { return semstyle.WrapSemantic(name) }
func WrapDirect(code string) string   { return semstyle.WrapDirect(code) }

// -- Registration --

func New() *semstyle.Styler { return semstyle.New() }

func RegisterConsoleTag(name, taggedValue string)  { semstyle.RegisterConsoleTag(name, taggedValue) }
func RegisterConsoleTagRaw(name, rawValue string)  { semstyle.RegisterConsoleTagRaw(name, rawValue) }
func RegisterThemeTag(name, taggedValue string)    { semstyle.RegisterThemeTag(name, taggedValue) }
func RegisterThemeTagRaw(name, rawValue string)    { semstyle.RegisterThemeTagRaw(name, rawValue) }
func RegisterSemanticTag(name, taggedValue string) { semstyle.RegisterSemanticTag(name, taggedValue) }
func RegisterSemanticTagRaw(name, rawValue string) { semstyle.RegisterSemanticTagRaw(name, rawValue) }
func RegisterHyperlinkTag(name string)             { semstyle.RegisterHyperlinkTag(name) }
func RegisterColor(name, value string)             { semstyle.RegisterColor(name, value) }
func GetRawTagCode(name string) string             { return semstyle.GetRawTagCode(name) }
func GetRawTagCodeWithPrefix(name, prefix string) string {
	return semstyle.GetRawTagCodeWithPrefix(name, prefix)
}
func RegisterFallback(name string, followChains bool, candidates ...string) {
	semstyle.RegisterFallback(name, followChains, candidates...)
}
func ClearFallbacks()                       { semstyle.ClearFallbacks() }
func AutoConsoleFallback() bool             { return semstyle.AutoConsoleFallback() }
func SetAutoConsoleFallback(enabled bool)   { semstyle.SetAutoConsoleFallback(enabled) }
func ConsoleTag(name string) string         { return semstyle.ConsoleTag(name) }
func GetColorDefinition(name string) string { return semstyle.GetColorDefinition(name) }
func GetConsoleColorDefinition(name string) string {
	return semstyle.GetConsoleColorDefinition(name)
}
func ResolveFallbackViaLookup(name string, lookup func(string) (string, bool)) (string, bool) {
	return semstyle.ResolveFallbackViaLookup(name, lookup)
}
func UnregisterColor(name string)     { semstyle.UnregisterColor(name) }
func UnregisterPrefix(prefix string)  { semstyle.UnregisterPrefix(prefix) }
func SetThemeMap(m map[string]string) { semstyle.SetThemeMap(m) }
func ClearThemeMap()                  { semstyle.ClearThemeMap() }
func ReplaceThemeTags(keep func(key string) bool, populate func(register func(name, rawValue string))) {
	semstyle.ReplaceThemeTags(keep, populate)
}
func ReplaceThemeTagsWithPrefix(prefix string, populate func(register func(name, rawValue string))) {
	semstyle.ReplaceThemeTagsWithPrefix(prefix, populate)
}

// ResetCustomColors does nothing.
//
// Deprecated: see (*Styler).ResetCustomColors.
func ResetCustomColors() {}

// BuildColorMap does nothing.
//
// Deprecated: see (*Styler).BuildColorMap.
func BuildColorMap() {}

// -- Color utilities --

func ToColor(s string) color.Color { return semstyle.ToColor(s) }
func ToColorCtx(ctx context.Context, s string) color.Color {
	return semstyle.ToColorCtx(ctx, s)
}
func ToColorStr(c color.Color) string                { return semstyle.ToColorStr(c) }
func GetHexForColor(name string) string              { return semstyle.GetHexForColor(name) }
func ResolveTcellColor(name string) tcellColor.Color { return semstyle.ResolveTcellColor(name) }
func IsTintSlot(name string) bool                    { return semstyle.IsTintSlot(name) }
func ColorFamily(c string) (family string, ok bool)  { return semstyle.ColorFamily(c) }
func BasicColor(c string) (basic string, ok bool)    { return semstyle.BasicColor(c) }

var BasicColors = semstyle.BasicColors

// -- Hyperlinks --

type HyperlinkMode = semstyle.HyperlinkMode

const (
	HyperlinkModeInline = semstyle.HyperlinkModeInline
	HyperlinkModeOff    = semstyle.HyperlinkModeOff
	HyperlinkModeAuto   = semstyle.HyperlinkModeAuto
)

func FileURL(path string) string                { return semstyle.FileURL(path) }
func FormatFilePath(path string) string         { return semstyle.FormatFilePath(path) }
func FormatFolderPath(path string) string       { return semstyle.FormatFolderPath(path) }
func FormatFileName(name, path string) string   { return semstyle.FormatFileName(name, path) }
func FormatFolderName(name, path string) string { return semstyle.FormatFolderName(name, path) }
func FormatFile(tag, path string, name ...string) string {
	return semstyle.FormatFile(tag, path, name...)
}
func FormatFolder(tag, path string, name ...string) string {
	return semstyle.FormatFolder(tag, path, name...)
}
func FormatUserFilePath(baseDir, fullPath string) string {
	return semstyle.FormatUserFilePath(baseDir, fullPath)
}
func FormatUserFolderPath(baseDir, fullPath string) string {
	return semstyle.FormatUserFolderPath(baseDir, fullPath)
}
func FormatLink(tag, label, url string) string { return semstyle.FormatLink(tag, label, url) }

// -- Profile --

func GetPreferredProfile() colorprofile.Profile  { return semstyle.GetPreferredProfile() }
func SetPreferredProfile(p colorprofile.Profile) { semstyle.SetPreferredProfile(p) }
func RunWithProfile(p colorprofile.Profile, fn func()) {
	semstyle.RunWithProfile(p, fn)
}

// -- Regex --

func GetDelimitedRegex() *regexp.Regexp { return semstyle.GetDelimitedRegex() }
func GetDirectRegex() *regexp.Regexp    { return semstyle.GetDirectRegex() }

// -- Delimiter config --

func SetDelimiters(semPre, semSuf, dirPre, dirSuf string) {
	semstyle.SetDelimiters(semPre, semSuf, dirPre, dirSuf)
	SemanticPrefix = semPre
	SemanticSuffix = semSuf
	DirectPrefix = dirPre
	DirectSuffix = dirSuf
}
