// Package semstyle provides a semantic terminal styling engine for Go.
//
// # Overview
//
// semstyle lets you write text with named, tag-based markup and resolve it to
// ANSI escape sequences at render time. Two tag types are supported:
//
//   - Semantic tags — {{|Name|}} — reference a named style resolved against a
//     style map. Change the map (e.g. load a theme) and every tag re-styles
//     without touching call sites.
//
//   - Direct tags — {{[fg:bg:flags]}} — inline ANSI styling, e.g.
//     {{[red:black:B]}} for bold red on black.
//
// # Tag flags
//
// The flags field of a direct tag uses single characters: B=Bold, D=Dim,
// U=Underline, I=Italic, L=Blink, R=Reverse, S=Strikethrough (uppercase=on,
// lowercase=off). H shifts the fg/bg color to its bright variant. A leading -
// resets all attributes before applying the remaining flags.
//
// # Style resolution
//
// Each [Styler] keeps two semantic maps: a console map (base/built-in tags)
// and a theme map (overrides loaded from a theme file). [ToANSI] without a
// prefix resolves against the console map; with a prefix ("" for the main
// theme) it resolves theme-first with console fallback.
//
// [Styler.RegisterFallback] declares one or more fallback candidates for an
// unregistered tag instead of it resolving to nothing. It applies
// everywhere a tag name is resolved -- ToANSI/ToTags, GetRawTagCode,
// GetColorDefinition:
//
//	semstyle.RegisterConsoleTag("Title", "{{[black::U]}}")
//	semstyle.RegisterFallback("TitleWarn", true, "Title")
//	semstyle.ToANSI("{{|TitleWarn|}}text{{[-]}}") // renders using Title's style
//
// followChains controls whether a candidate that isn't itself directly
// registered also follows its own separate RegisterFallback rule in turn:
// true (the common case) resolves it the same way GetRawTagCode would,
// chaining up to 8 hops (with a cycle guard); false only counts a
// candidate's direct value, useful for an ordered list of candidates that
// should stay self-contained rather than reaching into each candidate's
// independent wiring. Registering again for the same name replaces its
// previous rule entirely.
//
// Fallback rules are a structural relationship (e.g. "Radio falls back to
// Checkbox"), not per-theme data, so [Styler.ClearThemeMap] leaves them
// untouched -- register once and they keep applying across every later
// theme load/switch. Use [Styler.ClearFallbacks] to reset them explicitly.
//
// By default, a theme-mode lookup that misses the theme map automatically
// falls through to the console map too -- which can surprise a theme
// author who simply forgot to define a tag, since the resulting color has
// nothing to do with their theme. [Styler.SetAutoConsoleFallback](false)
// disables that automatic tier (plain console-mode calls are unaffected
// either way); [ConsoleTag] lets a specific tag opt back in as a
// RegisterFallback candidate.
//
// # Package-level vs per-instance
//
// A process-wide [Default] styler backs the package-level functions. Most
// programs only need this:
//
//	semstyle.RegisterConsoleTag("Notice", "{{[cyan::B]}}")
//	fmt.Println(semstyle.ToANSI("{{|Notice|}}hello{{[-]}}"))
//
// For multiple independent style configurations (e.g. different themes for
// different surfaces), create a [Styler] directly:
//
//	s := semstyle.New()
//	s.RegisterThemeTag("Title", "{{[magenta::B]}}")
//	out := s.ToANSI("{{|Title|}}Report{{[-]}}", "") // "" = the theme map
//
// # Hyperlinks
//
// Terminal hyperlinks (OSC 8) can be produced two ways:
//
// Register a tag name — its enclosed content becomes both the URL and label:
//
//	semstyle.RegisterHyperlinkTag("URL")
//	semstyle.ToANSI("{{|URL|}}https://example.com{{[-]}}")
//
// Or use an explicit URL as the final colon-field of any tag. The enclosed
// content is the visible text; the field is the URL. An empty field uses the
// content as both:
//
//	// Direct tag: fg:bg:flags:url
//	semstyle.ToANSI("{{[cyan::U:https://dockstarter.com]}}DockSTARTer Website{{[-]}}")
//
//	// Semantic tag: name:fg:bg:flags:url (empty fields keep registered style)
//	semstyle.ToANSI("{{|mylink::::https://dockstarter.com|}}DockSTARTer Website{{[-]}}")
//
// # Render policy
//
// By default [ToANSI] always emits ANSI, in full color. Set a policy to
// suppress color conditionally (e.g. when output is redirected):
//
//	semstyle.SetRenderPolicy(func() bool { return isTerminal() })
//
// # Tints
//
// [RegisterTint] registers a [Palette] under a key; while that key is active
// ([SetActiveTint], [RunWithTint], or [WithTint] for the …Ctx functions), the
// 16 standard ANSI colors and the base16/base24 slot names render as the
// palette's colors instead of plain ANSI codes.
//
// Rendered text keeps the tint it was rendered with. For text a program
// keeps and redraws, turn on [SetDeferTints]: tintable colors then render as
// placeholders naming the active key and slot, and [ResolveTints] fills in
// each key's current color in the finished output, so a tint change reaches
// every kept line on the next draw. [ResolveColor] gives a placeholder's
// current real color for color math.
//
// # Theming
//
// The semstyle/theme subpackage parses TOML theme files into style maps.
// Import it only when file-driven themes are needed:
//
//	import semtheme "github.com/GhostWriters/semstyle/theme"
//
//	data, _ := os.ReadFile("midnight.theme")
//	defaults, _ := semtheme.RegisterInto(data, "")
//	semstyle.ToANSI("{{|Title|}}Report{{[-]}}", "")
package semstyle
