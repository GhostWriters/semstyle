// Package semtheme is the optional theming layer for semstyle. It parses TOML
// theme files into resolved semantic style maps and registers them into the
// default styler. It knows nothing about app config, file paths, or logging:
// the host application finds theme data and hands it over.
//
// For lipgloss style conversion use the companion semstyle/lg package.
//
// # Theme file format
//
// A theme is a TOML file with four sections:
//
//   - [metadata] — name, description, author, an optional variant: dark,
//     light, or tinted (see [ThemeFile.Variant]), and optional base colors
//     (see [ThemeFile.ColorInfo]).
//   - [palette] — reusable color variables referenced as $name in style values.
//   - [styles] — semantic name → style value. Values may use direct tags
//     ({{[fg:bg:flags]}}), reference palette variables ($name), or reference
//     other styles, or the styler's own tags, by name.
//   - [defaults] — opaque app-defined table passed through without
//     interpretation; the consuming application decodes it into its own
//     settings (e.g. border styles, panel config).
//
// An optional [syntax] section overrides the tag delimiters used in the file.
//
// # Usage
//
// Parse and register a theme into the default styler in one call:
//
//	data, _ := os.ReadFile("midnight.theme")
//	defaults, err := semtheme.RegisterInto(data, "")
//	// defaults is the theme's [defaults] table as map[string]any
//
// To register under a namespace prefix (e.g. for previews or per-surface
// themes), pass a non-empty prefix:
//
//	semtheme.RegisterInto(data, "preview")
//	// Tags become "preview_Title", "preview_Error", etc.
//
// To work with the parsed form directly:
//
//	tf, _     := semtheme.Parse(data)
//	styles, _ := semtheme.ResolveColors(tf)
//	s := semstyle.New()
//	s.SetThemeMap(styles)
//	out := s.ToANSI("{{|Title|}}Report{{[-]}}", "") // "" = the theme map
package semtheme
