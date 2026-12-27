# semtheme

The optional **theming layer** for [`semstyle`](..) (this is the `semstyle/theme`
subpackage). It parses theme files (TOML) into resolved semantic style maps and registers
them into a `semstyle` styler.

`semtheme` depends only on `semstyle` and a TOML parser. It knows nothing about application
config, file paths, or logging — the host application discovers theme bytes (from disk, an
embed, a URL, …) and hands them here.

For **lipgloss style conversion** (`ToStyle`, `CodeToStyle`, `CodeToFlags`,
`MaintainBackground`) use the [`semstyle/lg`](../lg/README.md) package instead.

## Theme file format

A theme is TOML with semantic style definitions, an optional reusable palette, optional
custom delimiters, and optional UI defaults:

```toml
[metadata]
name        = "Midnight"
description = "Dark theme"
author      = "you"
variant     = "dark"               # optional: "dark", "light", or "tinted"
colors      = ["$accent", "$bg"]   # optional: base colors, as names or $palette names

[palette]
accent = "#7aa2f7"
bg     = "#1a1b26"

[styles]
Title   = "{{[$accent:$bg:B]}}"   # palette vars via $name
Error   = "{{[red::B]}}"
Notice  = "{{|Title|}}"            # semantic reference to another style
```

- **`[palette]`** entries are substituted (`$name`) into style values; palette entries may
  reference each other.
- **`[styles]`** values may use direct tags (`{{[fg:bg:flags]}}`), reference other styles in
  the file by name (in any case), or reference global semantic tags from the styler.
- Circular references are detected and reported as errors.

## Usage

```go
data, _ := os.ReadFile("midnight.theme")          // host fetches the bytes

// Parse + register directly into the default styler (prefix "" = the main theme):
defaults, err := semtheme.RegisterInto(data, "")

// …or work with the parsed form yourself:
tf, _      := semtheme.Parse(data)                // -> ThemeFile
styles, _  := semtheme.ResolveColors(tf)          // -> map[name]rawStyle
```

`RegisterInto` adds to what's registered: a style an earlier theme defined and this one
doesn't stays. When replacing a theme, call `semstyle.ClearThemeMap()` first, or
`semstyle.UnregisterPrefix(prefix)` for a prefixed one.

To register into a specific styler instance, resolve and apply the map:

```go
tf, _     := semtheme.Parse(data)
styles, _ := semtheme.ResolveColors(tf)
s := semstyle.New()
s.SetThemeMap(styles)
out := s.ToANSI("{{|Title|}}Report{{[-]}}", "")   // "" = resolve against the theme map
```

## API

### Theme file parsing

| Function | Purpose |
| --- | --- |
| `Parse(data)` | Unmarshal TOML → `ThemeFile` |
| `ResolveColors(tf)` | Resolve palette + semantic refs → `map[name]rawStyle` |
| `ResolveValue(raw, …)` | Resolve a single value string → raw `fg:bg:flags` |
| `RegisterInto(data, prefix)` | Parse, resolve, and register into the default styler under a prefix; returns the theme's opaque `[defaults]` table (`map[string]any`) |
| `PrefixTag(prefix, name)` | Join a namespace prefix with a tag name (`prefix_name`) |

## Types

- **`ThemeFile`** — the parsed theme: metadata, optional `[syntax]` delimiters, `[palette]`,
  `[styles]`, and `Defaults` (the opaque `[defaults]` table as `map[string]any`).
  `Variant()` returns its `[metadata] variant` (`dark`, `light`, or `tinted`), or detects
  `tinted` when its palette or styles name a base16/base24 slot (`base00`–`base17`), the
  colors a tint sets.
  `ColorInfo()` returns its `[metadata] colors` (`$palette` names resolved) and their kind:
  `monochrome` (one color family at most, counting bright and normal forms as one and black,
  white, and grays as none), `semi-monochrome` (monochrome colors, but its styles use other
  families too, listed in `Extra`), `multi-color`, or `tinted` (a color is a tint slot).

`semtheme` intentionally does **not** define a typed defaults struct. The `[defaults]` table
is app-specific UI vocabulary (borders, panels, …), so it's passed through untyped; the
consuming application decodes it into its own settings (e.g. with `mapstructure`).

## Prefixes

A non-empty `prefix` namespaces a theme's tags (`prefix_tagname`), so multiple themes can be
registered into one styler without collisions — useful for previews or per-surface themes.
