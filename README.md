# semstyle

A small engine for **semantic terminal styling** in Go. Write text with
named, tag-based markup and resolve it to ANSI escape sequences at render time:

```go
semstyle.ToANSI("{{|Error|}}failed{{[-]}}: {{[red::B]}}retry{{[-]}}")
```

It has no application, TTY, or config coupling: it depends only on `lipgloss` and its ANSI
helpers, plus `tcell/color` for color names.

## Tag format

The tag format is based on the color tag syntax used by
[cview](https://code.rocket9labs.com/tslocum/cview) /
[tview](https://github.com/rivo/tview), extended with semantic names, additional flags, and
hyperlink support.

### Direct tags

Direct tags apply inline styling immediately: `{{[fg:bg:flags]}}…{{[-]}}`

```text
{{[red:black:B]}}   ← bold red on black
{{[::U]}}           ← underline only; fg and bg unchanged
{{[green]}}         ← change fg only; bg and flags unchanged
{{[:blue]}}         ← change bg only; fg and flags unchanged
{{[-:blue]}}        ← reset fg to default, set bg to blue
{{[red:-]}}         ← set fg to red, reset bg to default
{{[-]}}             ← reset all styling
```

**Color values** — an ANSI color name (`red`, `bright-blue`, …) or its base16/base24 slot
(`base08`, …), a 256-color index (`202`), a W3C color name (`orange`), hex (`#ff8800`),
empty to leave the current color unchanged, `-` to reset that color to the terminal default,
or `~` to hard-reset that color to the terminal default using a multi-parameter SGR sequence
(useful when a compositor intercepts the standard single-parameter reset forms).

The difference between `-` and `~` matters when compositing:

- `-` emits a standard SGR reset (`\x1b[39m` / `\x1b[49m` / `\x1b[0m`). Tools like
  `MaintainBackground` intercept these and re-assert the parent container's colors.
- `~` emits a hard-reset variant (`\x1b[39;39m` / `\x1b[49;49m` / `\x1b[0;39;49m`) that
  bypasses interception, resetting all the way to the terminal's own default colors.
- A bare `{{[-]}}` (the close tag) uses `-`, so `MaintainBackground` will re-assert the
  parent background — use `{{[~]}}` if you explicitly want to escape to terminal default.

**Flags** (each is a single character):

| Flag | Meaning |
| --- | --- |
| `B` / `b` | Bold on / off |
| `D` / `d` | Dim on / off |
| `U` / `u` | Underline on / off |
| `I` / `i` | Italic on / off |
| `L` / `l` | Blink on / off |
| `R` / `r` | Reverse on / off |
| `S` / `s` | Strikethrough on / off |
| `H` | High Intensity: shifts fg/bg to bright variant (`red` → `bright-red`) |
| `-` (leading) | Reset all attributes first, then apply remaining flags |

A leading `-` in the flags field resets all text attributes (bold, underline, etc.) without
touching colors. It can stand alone to reset attributes only, or be combined with flags to
reset-then-set in one step:

```text
{{[::-]}}    ← reset all attributes; fg and bg unchanged
{{[::-B]}}   ← reset all attributes, then set bold; fg and bg unchanged
{{[-]}}      ← reset everything (fg, bg, and all attributes)
```

### Semantic tags

Semantic tags reference a **named style** resolved at render time against a style map:
`{{|Name|}}…{{[-]}}`

```text
{{|Error|}}something went wrong{{[-]}}
{{|Title|}}My App{{[-]}}
```

Change the style map (load a theme) and every semantic tag re-styles — no call sites change.
Semantic tags are the primary use case; direct tags are what semantic tags resolve *to*.

Semantic tags also accept optional per-use overrides in the same `fg:bg:flags` format,
applied on top of the registered style:

```text
{{|Error:yellow|}}           ← Error style but fg overridden to yellow
{{|Error:yellow:black:BU|}}  ← fg, bg, and flags all overridden
{{|Error::black|}}           ← bg overridden; fg left unchanged (empty field)
{{|Error:-:black|}}          ← bg overridden; fg reset to terminal default
{{|Error:yellow:-|}}         ← fg overridden; bg reset to terminal default
{{|Error:::-|}}              ← reset all attributes; fg and bg unchanged
{{|Error:::-B|}}             ← reset all attributes, then set bold; fg and bg unchanged
```

## Layout

- **`semstyle`** (this package) — the styling engine: tagged text in, ANSI text out.
  Import it alone if you only need tag-based styling and define styles in code.
- **`semstyle/lg`** — lipgloss integration layer. Re-exports the full `semstyle` API so
  most TUI applications only need this one import. Adds `MaintainBackground`, `ToStyle`,
  `CodeToStyle`, `CodeToFlags`, and `StyleFlags`. See [lg/README.md](lg/README.md).
- **`semstyle/theme`** — an optional layer that parses theme **files** (TOML) into style
  maps for the engine. Import it only if you want file-driven themes; it pulls in a TOML
  parser. See [theme/README.md](theme/README.md) and the [Theming](#theming) section below.

They're one module, three packages. Programs that only print import `semstyle`; TUI
applications typically import only `semstyle/lg` (which re-exports `semstyle`).

## Two ways to use it

### 1. Package-level (simple, one global config)

A process-wide `Default` styler backs the package functions. This is all most programs need:

```go
import "github.com/GhostWriters/semstyle"

semstyle.RegisterConsoleTag("Notice", "{{[cyan::B]}}")
fmt.Println(semstyle.ToANSI("{{|Notice|}}hello{{[-]}}"))
plain := semstyle.ToPlain(styled)   // remove all tags + ANSI
```

### 2. Per-instance `Styler` (multiple independent configs)

Each `Styler` owns its own tag/color maps, so you can run several independent style
configurations in one process (e.g. different themes for different surfaces):

```go
s := semstyle.New()
s.RegisterThemeTag("Title", "{{[magenta::B]}}")
out := s.ToANSI("{{|Title|}}Report{{[-]}}", "") // "" = resolve against the theme map
```

The package functions are thin delegators to `Default`, so the global API and the
per-instance API are identical in behavior.

## Style resolution

Each `Styler` keeps two semantic maps:

- **console map** — built-in / base tags (registered via `RegisterConsoleTag`).
- **theme map** — overrides loaded from a theme; takes precedence over the console map.

`ToANSI` without a prefix resolves against the console map; with a prefix (`""` for the
main theme) it resolves theme-first with console fallback. Supply a theme map with
`SetThemeMap` (or the `semtheme` companion package, which parses theme files into a map).
Tag names are case-insensitive.

### Tag fallbacks

`RegisterFallback(name, followChains, candidates...)` declares one or more fallback
candidates for `name`: when `name` has no value of its own in the map a lookup is for,
resolution tries each candidate in order and uses the first that resolves. For a theme
lookup, a rule stands in for the [automatic console fallback](#automatic-console-fallback):
a console tag that shares `name` is no longer picked up.

```go
semstyle.RegisterConsoleTag("Title", "{{[black::U]}}")
semstyle.RegisterFallback("TitleWarn", true, "Title")

semstyle.ToANSI("{{|TitleWarn|}}text{{[-]}}") // renders using Title's style
```

This applies everywhere a tag name is resolved — `ToANSI`/`ToTags` (inline `{{|name|}}`
text), `GetRawTagCode`, and `GetColorDefinition` — not just one call site, so a caller
that references `TitleWarn` by name in a dozen different places gets the fallback for
free without threading resolution logic through each of them. A tag's own value in that map
always wins over its fallback.

`followChains` controls whether a candidate that isn't itself directly registered also
follows its own separate `RegisterFallback` rule in turn:

- `true` (the common case) — a candidate is resolved the same way `GetRawTagCode` would,
  following its own rule too. With a single candidate this is a plain chain —
  `A → B → C` resolves correctly (up to 8 hops, with a cycle guard) even if only `C` is
  actually defined.
- `false` — only a candidate's own direct theme/console value counts. A candidate used
  this way doesn't inherit whatever fallback it might separately have when resolved on
  its own elsewhere — useful for an ordered list of candidates that should stay
  self-contained to `name`:

  ```go
  semstyle.RegisterThemeTag("Accent", "{{[cyan::B]}}")
  semstyle.RegisterFallback("Highlight", false, "Emphasis", "Accent")
  // "Emphasis" undefined -> falls through to "Accent"'s own style, ignoring
  // whatever fallback "Emphasis" might separately have when used elsewhere
  ```

Registering again for the same `name` replaces its previous rule entirely.

Fallback rules also apply when a *theme file itself* references a tag by name (e.g. one
style's value is `{{|OtherTag|}}`) and that tag has no definition of its own in the file
-- the `semtheme` companion package consults `ResolveFallbackViaLookup` against the
theme's own raw values before giving up, so an inline reference to a fallback-registered-
but-undefined tag resolves the same way a direct lookup of that tag would at runtime.
Register fallback rules before parsing any theme file that might rely on this (a
`sync.Once`-guarded registration function that runs before the first theme load works
well).

Fallback rules are typically a structural relationship in the caller's own tag-naming
scheme (e.g. "a `Radio` tag falls back to its `Checkbox` equivalent") rather than
per-theme data, so `ClearThemeMap` deliberately leaves them untouched — register them
once (e.g. at startup) and they'll keep applying across every subsequent theme
load/switch. Call `ClearFallbacks()` explicitly if a caller does want to reset them.

### Automatic console fallback

By default, a theme-mode lookup (`ToANSI`/`ToTags` with a prefix, `GetRawTagCode`,
`GetColorDefinition`) that doesn't find a tag in the theme map automatically falls
through to the console map. This can surprise a theme author who simply forgot to define a
tag: the color that appears comes from whatever unrelated console-map entry happens to share
that name, not from the active theme.

`SetAutoConsoleFallback(false)` disables that automatic tier, so an undefined theme tag
resolves to nothing (unstyled) instead — a missing definition becomes visible rather
than silently masked by an unrelated color. Plain console-mode calls (`ToANSI`/`ToTags`
with no prefix) are unaffected either way, since those already target the console map
directly rather than going through this secondary tier.

To opt specific tags back into console fallback after disabling the automatic tier, use
`ConsoleTag(name)` as a `RegisterFallback` candidate:

```go
semstyle.SetAutoConsoleFallback(false)
semstyle.RegisterFallback("Highlight", true, semstyle.ConsoleTag("Highlight"))
```

`ConsoleTag` returns a marked string, not a `"console:Name"`-style prefix — a plain
string like that would be visually ambiguous with the `Tag:fgColor` modifier convention
used elsewhere in this package's tag syntax, so `RegisterFallback` never interprets a
bare string that way.

## Key API

| Function / method | Purpose |
| --- | --- |
| `ToANSI(s, prefix...)` | Expand tags → ANSI; console map by default, theme map when prefix given |
| `ToTags(s, prefix...)` | Expand semantic tags → direct tags; stops before ANSI conversion |
| `ToPlain(s)` | Remove all tags **and** ANSI escapes → plain text |
| `StripTags(s)` | Remove tags only, leaving any existing ANSI intact |
| `ToColor(s)` | Color name or hex string → `color.Color` |
| `ToColorStr(c)` | `color.Color` → hex or ANSI index string |
| `Sprintf(fmt, a...)` | Format string then apply `ToANSI` |
| `RegisterConsoleTag(name, val)` / `…Raw` | Define a base semantic tag |
| `RegisterThemeTag(name, val)` / `…Raw` | Define a theme semantic tag |
| `RegisterFallback(name, followChains, candidates...)` | Resolve `name` as the first resolvable candidate when `name` itself is unregistered |
| `SetAutoConsoleFallback(enabled)` | Enable/disable the automatic theme→console fallback tier (on by default) |
| `ConsoleTag(name)` | `RegisterFallback` candidate meaning "console map only," for opting a tag back in |
| `ClearFallbacks()` | Remove all registered fallback rules |
| `ResolveFallbackViaLookup(name, lookup)` | Resolve `name`'s registered fallback rule against a caller-supplied `lookup` instead of this Styler's own maps — for a theme-file parser resolving inline tag references against its own raw values |
| `SetThemeMap(m)` | Replace the theme map wholesale |
| `SetRenderPolicy(fn)` | Gate rendering (return false → `ToPlain` instead of color) |
| `RegisterTint(key, p)` / `UnregisterTint(key)` | Register or remove a named tint palette |
| `SetActiveTint(key)` / `RunWithTint(key, fn)` / `BeginTint(key)` | Make a tint active process-wide, or for one render pass |
| `WithTint(ctx, key)` | Carry a tint key in a context for the `…Ctx` functions |
| `SetDeferTints(on)` / `DeferTints()` | Render tintable colors as placeholders (see [Deferred tints](#deferred-tints)) |
| `ResolveTints(s, defaultKey)` | Replace placeholders in finished output with current tint colors |
| `ReleaseTintKey(key)` | Unregister a tint key that won't be used again and free its placeholder ID |
| `ResolveColor(c)` / `ResolveColorWithDefault(c, defaultKey)` | A placeholder's current real color, for color math; a keyless placeholder resolves with the active tint key, or `defaultKey` |
| `BrightPlaceholder(c)` | A placeholder's bright-slot form |
| `New()` | Create an independent `*Styler` |
| `(*Styler).SetDelimiters(…)` | Customize this Styler's tag delimiters |
| `(*Styler).RegisterHyperlinkTag(name)` | Make a tag render its content as a terminal hyperlink |

## Converting to lipgloss styles

`ToANSI` produces terminal escape sequences for plain output. The `semstyle/lg` package
adds lipgloss integration — import it aliased as `semstyle` and you get the full API plus:

```go
import semstyle "github.com/GhostWriters/semstyle/lg"

// Render tagged text against a parent container background in one call:
out := semstyle.ToANSIOnBackground("{{|Error|}}oops{{[-]}}", parentStyle)

// Build a lipgloss style from tags:
style := semstyle.ToStyle(semstyle.Default, "{{|Error|}}", base, base)

// Maintain background on already-rendered ANSI from a third-party component:
safe := semstyle.MaintainBackground(alreadyRendered, parentStyle)
```

Use `ToTags` directly when passing styled text to a TUI compositor that understands direct
tags natively rather than ANSI escapes. See [lg/README.md](lg/README.md) for the full
lipgloss API.

## Delimiters

The default delimiters are `{{|`…`|}}` (semantic) and `{{[`…`]}}` (direct). Each `Styler`
gets these at construction and can override them independently:

```go
s := semstyle.New()
s.SetDelimiters("{|", "|}", "{[", "]}")   // this Styler only
```

`semstyle.SetDelimiters(...)` (package-level) changes the standard values and applies them
to `Default`. Delimiters are per-`Styler` state, so different stylers can use different
markup syntaxes in the same process.

## Hyperlinks

There are two ways to produce terminal hyperlinks (OSC 8).

### Registered hyperlink tags

Register a tag name — its enclosed content becomes the URL, displayed as-is:

```go
semstyle.RegisterHyperlinkTag("URL")
semstyle.ToANSI("{{|URL|}}https://example.com{{[-]}}") // URL is both destination and label
```

The registration lives on the `Styler` (independent of style maps), so it persists across
theme changes.

### Inline explicit hyperlinks

Add a URL as the final colon-field of any tag. The enclosed content is the visible display
text; the field is the link destination. An empty field uses the content as both:

**Direct tag** — URL is the 4th field (`fg:bg:flags:url`):

```text
{{[cyan::U:https://dockstarter.com]}}DockSTARTer Website{{[-]}}
{{[cyan::U:]}}https://dockstarter.com{{[-]}}   ← empty field: content shown as both URL and text
```

**Semantic tag** — URL is the 5th field (`name:fg:bg:flags:url`); use empty fields to
keep the registered style with no color overrides:

```text
{{|mylink:red:black:B:https://dockstarter.com|}}DockSTARTer Website{{[-]}}
{{|mylink::::https://dockstarter.com|}}DockSTARTer Website{{[-]}}   ← no overrides
```

Both forms work whether or not the tag is also registered as a hyperlink tag — the explicit
URL field always takes precedence as the link destination.

## Render policy

By default `ToANSI` always emits ANSI. A host that wants to suppress color when output is
redirected (or any other condition) sets a policy:

```go
semstyle.SetRenderPolicy(func() bool { return isTerminal() })
```

When the policy returns false, `ToANSI` strips instead of rendering.

## Tints

A tint replaces the 16 standard ANSI colors (and the base16/base24 slot names) with literal
colors from a palette, instead of the plain ANSI codes those names otherwise render as:

```go
semstyle.RegisterTint("dracula", semstyle.Palette{Cyan: "#8be9fd", Red: "#ff5555"})
semstyle.RunWithTint("dracula", func() {
    fmt.Println(semstyle.ToANSI("{{[cyan]}}tinted{{[-]}}"))
})
```

`SetActiveTint` sets the process-wide tint, `RunWithTint`/`BeginTint` set it for one render
pass under a lock, and `WithTint` carries a key in a `context.Context` for the `…Ctx`
functions. A slot the palette leaves empty renders as its plain ANSI color.

### Deferred tints

Text rendered with a tint keeps that tint's colors, so text a program renders once and keeps
(a cache, a scrollback buffer) goes stale when the tint changes. Deferred tints avoid that:
with `SetDeferTints(true)`, each color a tint can set renders as a placeholder naming the
active tint key and the slot. `ResolveTints` then swaps each placeholder in the finished
output for that key's current color, or the plain ANSI color when the key has no tint:

```go
semstyle.SetDeferTints(true)
line := semstyle.ToANSI("{{[cyan]}}kept{{[-]}}")   // placeholders; safe to keep
// ...later, for each frame:
frame := semstyle.ResolveTints(line, "dracula")    // the tint as it is now
```

Each region keeps the key that was active when it rendered, so one frame can mix tints.
Up to 64 tint keys (counting the empty one) can have placeholders at once; call
`ReleaseTintKey` for a key that's done for good (a closed preview, say) to free its slot.
Placeholders without a key resolve with `ResolveTints`' default key. Turn deferral on only
for output that passes through `ResolveTints` before it reaches a terminal.

A placeholder is a truecolor value with red `0x01` and high green and blue (`#01c0e0` and up),
away from the near-black colors real output uses; while deferral is on, a literal color in
that range is nudged by one step so it can't be mistaken for one. Code that needs a color's
real values (contrast, blending) calls `ResolveColor` first, or `ResolveColorWithDefault` with
the same default key it passes to `ResolveTints`. Each `ResolveTints` call reads each tint
once, so a tint changing mid-call can't mix old and new colors in one string.

## Theming

The `semstyle/theme` subpackage parses theme **files** (TOML) into a style map you can hand
to a styler. It's optional — import it only for file-driven themes.

```go
import (
    "github.com/GhostWriters/semstyle"
    semtheme "github.com/GhostWriters/semstyle/theme"
)

data, _ := os.ReadFile("midnight.theme")
defaults, _ := semtheme.RegisterInto(data, "") // parse + register into the Default styler
// `defaults` is the theme's opaque [defaults] table (map[string]any) for your app to interpret.
fmt.Println(semstyle.ToANSI("{{|Title|}}Report{{[-]}}", ""))
```

A theme file carries `[metadata]`, an optional `[palette]` (reusable `$vars`), `[styles]`
(semantic name → style, may reference palette vars or other styles), optional `[syntax]`
delimiter overrides, and an opaque `[defaults]` table that `semtheme` passes through without
interpreting (so any app can define whatever UI defaults it wants). Full details and the
theme-file format are in [theme/README.md](theme/README.md).

## Notes

- **Delimiters** and **hyperlink tags** are per-`Styler`; the package-level standard
  delimiter values seed each new `Styler`.
- Rendered text always carries its **full colors**. Converting them to what the terminal
  supports is up to the program, e.g. with `colorprofile.Writer`; `GetPreferredProfile` gives
  the profile detected for stderr, process-wide.
- Hard-reset constants (`CodeHardReset`, etc.) are multi-parameter SGR variants useful when
  a compositor intercepts single-parameter resets.
