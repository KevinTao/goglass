package sfsymbol

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

var (
	fallbackMu     sync.RWMutex
	customFallback = make(map[string]*ui.SVG)
	parsedBuiltin  = make(map[string]*ui.SVG)
)

// RegisterFallback registers a process-wide fallback SVG for an SF Symbol name
// (used on non-Apple platforms, CGO_ENABLED=0 builds, or when the OS does not
// have that symbol). Calling it with svg == nil removes the custom override.
func RegisterFallback(name string, svg *ui.SVG) {
	if name == "" {
		return
	}
	fallbackMu.Lock()
	if svg == nil {
		delete(customFallback, name)
	} else {
		customFallback[name] = svg
	}
	fallbackMu.Unlock()
}

// RegisterFallbacks registers multiple process-wide fallback SVGs at once.
func RegisterFallbacks(m map[string]*ui.SVG) {
	if len(m) == 0 {
		return
	}
	fallbackMu.Lock()
	for k, v := range m {
		if k == "" {
			continue
		}
		if v == nil {
			delete(customFallback, k)
		} else {
			customFallback[k] = v
		}
	}
	fallbackMu.Unlock()
}

// resolveFallback finds the best fallback SVG for name:
//  1. explicit per-instance Fallback(svg)
//  2. process-wide RegisterFallback(name, svg) (exact or normalized base name)
//  3. built-in cross-platform SVG table (exact or normalized base name)
func resolveFallback(name string, explicit *ui.SVG) *ui.SVG {
	if explicit != nil {
		return explicit
	}
	if name == "" {
		return nil
	}

	candidates := fallbackCandidates(name)

	fallbackMu.RLock()
	for _, cand := range candidates {
		if svg := customFallback[cand]; svg != nil {
			fallbackMu.RUnlock()
			return svg
		}
	}
	for _, cand := range candidates {
		if svg := parsedBuiltin[cand]; svg != nil {
			fallbackMu.RUnlock()
			return svg
		}
	}
	fallbackMu.RUnlock()

	for _, cand := range candidates {
		raw, ok := builtinFallbackSVGs[cand]
		if !ok {
			continue
		}
		svg, err := ui.ParseSVG([]byte(raw))
		if err != nil || svg == nil {
			continue
		}
		fallbackMu.Lock()
		parsedBuiltin[cand] = svg
		fallbackMu.Unlock()
		return svg
	}
	return nil
}

// fallbackCandidates returns name followed by progressively simplified base
// names (stripping .fill, .circle, .square, .badge.*, etc.) so a compact set
// of built-in SVGs covers common SF Symbol variants automatically.
func fallbackCandidates(name string) []string {
	out := []string{name}
	add := func(s string) {
		if s == "" {
			return
		}
		for _, prev := range out {
			if prev == s {
				return
			}
		}
		out = append(out, s)
	}

	cur := name
	if base, ok := strings.CutSuffix(cur, ".fill"); ok {
		add(base)
		cur = base
	}
	if idx := strings.Index(cur, ".badge."); idx > 0 {
		add(cur[:idx])
		add(cur[:idx] + ".fill")
	}
	for _, suffix := range []string{".circle", ".square", ".rectangle", ".slash"} {
		if base, ok := strings.CutSuffix(cur, suffix); ok {
			add(base)
		}
	}
	if dot := strings.IndexByte(cur, '.'); dot > 0 {
		add(cur[:dot])
	}
	return out
}

const (
	svgOpenStroke = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`
	svgOpenFill   = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">`
	svgClose      = `</svg>`
)

// builtinFallbackSVGs holds clean, MIT-style 24x24 geometric SVGs (authored
// independently, not extracted from Apple assets) parsed lazily on first use.
var builtinFallbackSVGs = map[string]string{
	// General & actions
	"plus":                    svgOpenStroke + `<path d="M5 12h14"/><path d="M12 5v14"/>` + svgClose,
	"minus":                   svgOpenStroke + `<path d="M5 12h14"/>` + svgClose,
	"xmark":                   svgOpenStroke + `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>` + svgClose,
	"checkmark":               svgOpenStroke + `<path d="M20 6 9 17l-5-5"/>` + svgClose,
	"checkmark.circle":        svgOpenStroke + `<circle cx="12" cy="12" r="9"/><path d="m9 12 2 2 4-4"/>` + svgClose,
	"checkmark.circle.fill":   svgOpenStroke + `<circle cx="12" cy="12" r="9"/><path d="m9 12 2 2 4-4"/>` + svgClose,
	"checkmark.seal":          svgOpenStroke + `<circle cx="12" cy="12" r="9"/><path d="m9 12 2 2 4-4"/>` + svgClose,
	"magnifyingglass":         svgOpenStroke + `<circle cx="11" cy="11" r="7.5"/><path d="m20 20-4.2-4.2"/>` + svgClose,
	"trash":                   svgOpenStroke + `<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>` + svgClose,
	"pencil":                  svgOpenStroke + `<path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/>` + svgClose,
	"square.and.pencil":       svgOpenStroke + `<path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/>` + svgClose,
	"paperplane":              svgOpenStroke + `<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>` + svgClose,
	"paperplane.fill":         svgOpenFill + `<path d="m22 2-7 20-4-9-9-4Z"/>` + svgClose,
	"gearshape":               svgOpenStroke + `<circle cx="12" cy="12" r="3"/><path d="M12 2v2.5M12 19.5V22M4.93 4.93l1.77 1.77M17.3 17.3l1.77 1.77M2 12h2.5M19.5 12H22M4.93 19.07l1.77-1.77M17.3 6.7l1.77-1.77"/>` + svgClose,
	"slider.horizontal.3":     svgOpenStroke + `<line x1="4" y1="6" x2="20" y2="6"/><circle cx="9" cy="6" r="2"/><line x1="4" y1="12" x2="20" y2="12"/><circle cx="15" cy="12" r="2"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="10" cy="18" r="2"/>` + svgClose,
	"ellipsis":                svgOpenFill + `<circle cx="5" cy="12" r="1.6"/><circle cx="12" cy="12" r="1.6"/><circle cx="19" cy="12" r="1.6"/>` + svgClose,
	"line.3.horizontal":       svgOpenStroke + `<line x1="4" y1="7" x2="20" y2="7"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="17" x2="20" y2="17"/>` + svgClose,

	// Navigation & arrows
	"house":                       svgOpenStroke + `<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V20h14V9.5"/>` + svgClose,
	"chevron.left":                svgOpenStroke + `<path d="m15 18-6-6 6-6"/>` + svgClose,
	"chevron.right":               svgOpenStroke + `<path d="m9 18 6-6-6-6"/>` + svgClose,
	"chevron.up":                  svgOpenStroke + `<path d="m18 15-6-6-6 6"/>` + svgClose,
	"chevron.down":                svgOpenStroke + `<path d="m6 9 6 6 6-6"/>` + svgClose,
	"arrow.up":                    svgOpenStroke + `<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>` + svgClose,
	"arrow.down":                  svgOpenStroke + `<path d="m19 12-7 7-7-7"/><path d="M12 5v14"/>` + svgClose,
	"arrow.left":                  svgOpenStroke + `<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>` + svgClose,
	"arrow.right":                 svgOpenStroke + `<path d="m12 5 7 7-7 7"/><path d="M5 12h14"/>` + svgClose,
	"arrow.clockwise":             svgOpenStroke + `<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/>` + svgClose,
	"arrow.triangle.2.circlepath": svgOpenStroke + `<path d="M21 12a9 9 0 0 0-15.5-6.3"/><path d="M3 4v5h5"/><path d="M3 12a9 9 0 0 0 15.5 6.3"/><path d="M21 20v-5h-5"/>` + svgClose,

	// Media & audio
	"play":            svgOpenStroke + `<polygon points="6 4 20 12 6 20 6 4"/>` + svgClose,
	"play.fill":       svgOpenFill + `<polygon points="6 4 20 12 6 20 6 4"/>` + svgClose,
	"pause":           svgOpenStroke + `<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>` + svgClose,
	"pause.fill":      svgOpenFill + `<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>` + svgClose,
	"stop":            svgOpenStroke + `<rect x="5" y="5" width="14" height="14" rx="2"/>` + svgClose,
	"stop.fill":       svgOpenFill + `<rect x="5" y="5" width="14" height="14" rx="2"/>` + svgClose,
	"speaker":         svgOpenStroke + `<polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M19 5a10 10 0 0 1 0 14"/>` + svgClose,
	"waveform":        svgOpenStroke + `<path d="M4 10v4"/><path d="M8 6v12"/><path d="M12 3v18"/><path d="M16 7v10"/><path d="M20 10v4"/>` + svgClose,

	// Favorites, status & alerts
	"heart":                  svgOpenStroke + `<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3 .5-4.5 2-1.5-1.5-2.7-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7Z"/>` + svgClose,
	"heart.fill":             svgOpenFill + `<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3 .5-4.5 2-1.5-1.5-2.7-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7Z"/>` + svgClose,
	"star":                   svgOpenStroke + `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>` + svgClose,
	"star.fill":              svgOpenFill + `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>` + svgClose,
	"sparkles":               svgOpenStroke + `<path d="m12 3-1.8 5.2L5 10l5.2 1.8L12 17l1.8-5.2L19 10l-5.2-1.8Z"/><path d="M5 3v4M3 5h4M19 17v4M17 19h4"/>` + svgClose,
	"bell":                   svgOpenStroke + `<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>` + svgClose,
	"lock":                   svgOpenStroke + `<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>` + svgClose,
	"exclamationmark.triangle": svgOpenStroke + `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>` + svgClose,
	"info.circle":            svgOpenStroke + `<circle cx="12" cy="12" r="9"/><path d="M12 16v-4"/><path d="M12 8h.01"/>` + svgClose,

	// Connectivity, files, people & weather
	"wifi":             svgOpenStroke + `<path d="M12 20h.01"/><path d="M8.5 16.5a5 5 0 0 1 7 0"/><path d="M5 12.9a10 10 0 0 1 14 0"/><path d="M2 9.4a14.5 14.5 0 0 1 20 0"/>` + svgClose,
	"person":           svgOpenStroke + `<circle cx="12" cy="8" r="4"/><path d="M20 21a8 8 0 0 0-16 0"/>` + svgClose,
	"folder":           svgOpenStroke + `<path d="M3 6a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>` + svgClose,
	"envelope":         svgOpenStroke + `<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 7 9 6 9-6"/>` + svgClose,
	"calendar":         svgOpenStroke + `<rect x="3" y="4" width="18" height="18" rx="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/>` + svgClose,
	"clock":            svgOpenStroke + `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>` + svgClose,
	"sun":              svgOpenStroke + `<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>` + svgClose,
	"moon":             svgOpenStroke + `<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z"/>` + svgClose,
	"cloud":            svgOpenStroke + `<path d="M17.5 19H7a4.5 4.5 0 0 1-.5-8.97A6 6 0 0 1 18 11a4 4 0 0 1-.5 8Z"/>` + svgClose,
	"flame":            svgOpenStroke + `<path d="M12 3c.5 3.5 5 5.5 5 10a5 5 0 1 1-10 0c0-2.5 1.5-4.5 3-6-.2 1.8.8 2.8 2 2.8 0-2.5-1-4.8 0-6.8Z"/>` + svgClose,
	"battery":          svgOpenStroke + `<rect x="2" y="7" width="17" height="10" rx="2"/><line x1="22" y1="10" x2="22" y2="14"/><path d="M6 10v4M10 10v4M14 10v4"/>` + svgClose,
	"square.stack":     svgOpenStroke + `<path d="m12 3 9 4.5-9 4.5-9-4.5Z"/><path d="m3 12 9 4.5 9-4.5"/><path d="m3 16.5 9 4.5 9-4.5"/>` + svgClose,
	"doc":              svgOpenStroke + `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z"/><path d="M14 2v6h6"/>` + svgClose,
	"photo":            svgOpenStroke + `<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m21 15-5-5L5 20"/>` + svgClose,
}
