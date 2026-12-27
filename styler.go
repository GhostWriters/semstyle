package semstyle

import (
	"regexp"
	"strings"
	"sync"
)

// Styler is an independent semantic-styling configuration: its own tag maps, delimiters,
// and render policy. Create one with New; the zero value isn't usable. Multiple Stylers can
// coexist in one process without sharing state. The package-level functions operate on
// Default, so the simple global API and the per-instance API are both available.
//
// Tints and the color profile are package-level: they describe the session and the output
// terminal, not an individual style configuration.
type Styler struct {
	mu sync.RWMutex

	// consoleMap: built-in (base) semantic tag -> raw style code.
	consoleMap map[string]string
	// themeMap: theme-loaded semantic tag -> raw style code (takes precedence over console).
	themeMap map[string]string
	// fallbackMap: tag name -> its registered fallback rule (one or more
	// candidate tag names to consult when the first isn't registered in
	// either map). Populated via RegisterFallback; consulted by every
	// tag-resolution path (GetRawTagCode, GetColorDefinition, and inline
	// "{{|name|}}" text expansion) so a fallback rule applies uniformly
	// wherever a tag can appear, not just one call site.
	fallbackMap map[string]fallbackRule
	// disableAutoConsoleFallback, when true, stops directLookup from
	// automatically checking the console map once the theme map lookup
	// fails. See SetAutoConsoleFallback.
	disableAutoConsoleFallback bool
	// activeThemePrefix, when non-empty, is the namespace every theme-mode
	// lookup made WITHOUT an explicit prefix resolves in -- isolated, never
	// falling through to the unprefixed theme. See SetActiveThemePrefix.
	activeThemePrefix string

	// renderPolicy, when non-nil, replaces the package-level RenderPolicy for this
	// Styler: returning false makes ToANSI strip instead of render.
	renderPolicy func() bool

	// Tag delimiters and their compiled regexes (per-instance). Defaults come from the
	// package-level SemanticPrefix/Suffix and DirectPrefix/Suffix; override per Styler
	// with SetDelimiters.
	semPre, semSuf string
	dirPre, dirSuf string
	semanticRegex  *regexp.Regexp
	directRegex    *regexp.Regexp
	resetRegex     *regexp.Regexp
	delimitedRegex *regexp.Regexp

	// hyperlinkTags: semantic tag names (lowercased) whose content, up to the next reset,
	// is rendered as a terminal hyperlink. Empty by default (no special hyperlink handling).
	hyperlinkTags map[string]bool
	// hyperlinkRegex matches those tags with their content; nil without any.
	hyperlinkRegex *regexp.Regexp

	// hyperlinkMode, when non-nil, overrides HyperlinkModeFunc for renders through this
	// Styler specifically -- set via SetHyperlinkMode. Lets one call site force a mode
	// (mirroring glamour's per-renderer WithHyperlinkMode option) without changing the
	// process-wide default every other Styler/the Default instance still uses.
	hyperlinkMode *HyperlinkMode
}

// New returns a Styler with no tags and the standard delimiters (the package-level
// SemanticPrefix/Suffix and DirectPrefix/Suffix values).
func New() *Styler {
	s := &Styler{
		consoleMap:  make(map[string]string),
		themeMap:    make(map[string]string),
		fallbackMap: make(map[string]fallbackRule),
		semPre:      SemanticPrefix,
		semSuf:      SemanticSuffix,
		dirPre:      DirectPrefix,
		dirSuf:      DirectSuffix,
	}
	s.rebuildRegexes()
	return s
}

// SetDelimiters overrides this Styler's tag delimiters and rebuilds its regexes.
// semPre/semSuf wrap semantic tag names; dirPre/dirSuf wrap direct style codes.
// Call it before rendering starts: it isn't safe alongside other calls.
func (st *Styler) SetDelimiters(semPre, semSuf, dirPre, dirSuf string) {
	st.semPre, st.semSuf, st.dirPre, st.dirSuf = semPre, semSuf, dirPre, dirSuf
	st.rebuildRegexes()
}

// Delimiters returns this Styler's current semantic and direct delimiters.
func (st *Styler) Delimiters() (semPre, semSuf, dirPre, dirSuf string) {
	return st.semPre, st.semSuf, st.dirPre, st.dirSuf
}

// Default is the process-wide Styler that the package-level functions delegate to.
var Default = New()

// SetRenderPolicy sets the policy ToANSI consults for this Styler in place of the
// package-level RenderPolicy: while fn returns false, text is stripped instead of
// rendered. A nil fn goes back to RenderPolicy.
func (st *Styler) SetRenderPolicy(fn func() bool) {
	st.mu.Lock()
	st.renderPolicy = fn
	st.mu.Unlock()
}

// renders reports whether ToANSI renders, rather than strips.
func (st *Styler) renders() bool {
	st.mu.RLock()
	policy := st.renderPolicy
	st.mu.RUnlock()
	if policy == nil {
		policy = RenderPolicy
	}
	return policy == nil || policy()
}

// SetHyperlinkMode forces this Styler's inline hyperlink tags to render in mode,
// overriding HyperlinkModeFunc for this instance only -- other Stylers (including
// Default) keep consulting HyperlinkModeFunc as normal. Use ClearHyperlinkMode to go
// back to that shared default.
func (st *Styler) SetHyperlinkMode(mode HyperlinkMode) {
	st.mu.Lock()
	st.hyperlinkMode = &mode
	st.mu.Unlock()
}

// ClearHyperlinkMode removes a mode set by SetHyperlinkMode, reverting this Styler to
// consulting HyperlinkModeFunc (or HyperlinkModeInline if that's nil too).
func (st *Styler) ClearHyperlinkMode() {
	st.mu.Lock()
	st.hyperlinkMode = nil
	st.mu.Unlock()
}

// resolveHyperlinkMode returns this Styler's effective hyperlink mode: its own
// SetHyperlinkMode override when set, else HyperlinkModeFunc's result, else
// HyperlinkModeInline.
func (st *Styler) resolveHyperlinkMode() HyperlinkMode {
	st.mu.RLock()
	override := st.hyperlinkMode
	st.mu.RUnlock()
	if override != nil {
		return *override
	}
	if HyperlinkModeFunc != nil {
		return HyperlinkModeFunc()
	}
	return HyperlinkModeInline
}

// SetThemeMap replaces the theme map wholesale with a copy of m: raw style codes by
// tag name, in any case.
func (st *Styler) SetThemeMap(m map[string]string) {
	themeMap := make(map[string]string, len(m))
	for name, rawValue := range m {
		themeMap[strings.ToLower(name)] = rawValue
	}
	st.mu.Lock()
	st.themeMap = themeMap
	st.mu.Unlock()
}

// RegisterHyperlinkTag marks a semantic tag whose content (everything from the tag up to
// the next reset, e.g. {{[-]}}) should be rendered as a terminal hyperlink, with the tag
// content's plain text used as the link destination. For example, registering "URL" makes
// {{|URL|}}https://example.com{{[-]}} a clickable link. Off by default; call once per tag.
func (st *Styler) RegisterHyperlinkTag(name string) {
	st.mu.Lock()
	if st.hyperlinkTags == nil {
		st.hyperlinkTags = make(map[string]bool)
	}
	st.hyperlinkTags[strings.ToLower(name)] = true
	st.rebuildHyperlinkRegexLocked()
	st.mu.Unlock()
}

// --- package-level delegators to Default ---

func SetRenderPolicy(fn func() bool)   { Default.SetRenderPolicy(fn) }
func SetThemeMap(m map[string]string)  { Default.SetThemeMap(m) }
func RegisterHyperlinkTag(name string) { Default.RegisterHyperlinkTag(name) }
