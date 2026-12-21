// Package landing is a kit for marketing pages, taken from housecat.com/mail:
// a page frame and navbar, a hero on a drifting backdrop with a product shot in
// a browser window, pinned scroll steps whose visuals animate when shown,
// sections, a feature grid, a call-to-action card and a footer.
//
// Its styles are landing.css, imported by ui/app/css/input.css into ui.css,
// and its script is browser/landing.ts, built into ui/dist/landing.js.
package landing

import (
	"strconv"

	"github.com/a-h/templ"

	"github.com/housecat-inc/scratch/ui/app"
)

// Palette colours a hero's drifting backdrop.
type Palette string

const (
	Mint   Palette = "landing-mint"
	Sea    Palette = "landing-sea"
	Violet Palette = "landing-violet"
)

// Link is a labelled href, for the navbar, the footer and calls to action.
type Link struct {
	Href  string
	Label string
}

// Asset is the versioned URL of a file in ui/dist.
func Asset(name string) string {
	return app.AssetsPath + name + "?v=" + app.Version
}

// Delay is a style setting a visual part's --d, its delay in milliseconds once
// the visual plays: the stagger in an animated visual's choreography.
func Delay(ms int) templ.SafeCSS {
	return templ.SafeCSS("--d: " + strconv.Itoa(ms) + "ms")
}

// Motion presets for a Visual's parts: each declares the part's start frame
// and its transition to the end frame, which waits for the part's --d.
const (
	FadeIn         = "in-data-[play=start]:opacity-0 in-data-[play=run]:transition-opacity in-data-[play=run]:duration-500 in-data-[play=run]:delay-(--d)"
	FadeUp         = "in-data-[play=start]:translate-y-3 in-data-[play=start]:opacity-0 in-data-[play=run]:transition-[opacity,translate] in-data-[play=run]:duration-500 in-data-[play=run]:ease-[cubic-bezier(0.2,0.7,0.2,1)] in-data-[play=run]:delay-(--d)"
	Pop            = "in-data-[play=start]:scale-75 in-data-[play=start]:opacity-0 in-data-[play=run]:transition-[opacity,scale] in-data-[play=run]:duration-400 in-data-[play=run]:ease-[cubic-bezier(0.34,1.56,0.64,1)] in-data-[play=run]:delay-(--d)"
	SlideFromLeft  = "in-data-[play=start]:-translate-x-full in-data-[play=run]:transition-transform in-data-[play=run]:duration-600 in-data-[play=run]:ease-[cubic-bezier(0.2,0.7,0.2,1)] in-data-[play=run]:delay-(--d)"
	SlideFromRight = "in-data-[play=start]:translate-x-full in-data-[play=run]:transition-transform in-data-[play=run]:duration-600 in-data-[play=run]:ease-[cubic-bezier(0.2,0.7,0.2,1)] in-data-[play=run]:delay-(--d)"
	Type           = "in-data-[play=start]:[clip-path:inset(0_100%_0_0)] in-data-[play=run]:transition-[clip-path] in-data-[play=run]:duration-1200 in-data-[play=run]:ease-[steps(42)] in-data-[play=run]:delay-(--d)"
)
