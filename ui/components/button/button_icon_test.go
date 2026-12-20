package button

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestButtonIcon(t *testing.T) {
	tests := []struct {
		_name    string
		in       IconProps
		contains []string
		notClass []string
		notIn    []string
	}{
		{
			_name:    "its own slot keeps it apart from Button in the DOM",
			in:       IconProps{Size: IconSizeLg},
			contains: []string{`data-slot="button-icon"`, `data-variant="ghost"`, `data-size="lg"`, `data-corner="circle"`, "squircle-full"},
		},
		{
			// --accent equals --primary in this theme, so a ghost that hovered to
			// bg-accent would fill with the primary teal.
			_name:    "ghost is the default variant and hovers to a neutral",
			in:       IconProps{Size: IconSizeLg},
			contains: []string{"hover:bg-ghost-hover"},
			notClass: []string{"bg-primary", "border", "hover:bg-accent"},
		},
		{
			_name:    "squircle corners",
			in:       IconProps{Corner: IconCornerSquircle, Size: IconSizeLg},
			contains: []string{`data-corner="squircle"`, "squircle-lg", "squircle-amt-1.5"},
			notClass: []string{"squircle-full", "squircle-amt-1"},
		},
		{
			_name:    "outline variant",
			in:       IconProps{Size: IconSizeLg, Variant: IconVariantOutline},
			contains: []string{"border", "bg-background"},
			notClass: []string{"bg-primary"},
		},
		{
			// A fingertip needs 44px; the floor is its own utility beside the
			// size, so the box grows below docked and nowhere
			// else. A tablet at docked width keeps the docked size.
			_name:    "lg size, with the compact floor below docked",
			in:       IconProps{Size: IconSizeLg},
			contains: []string{"size-9", "max-docked:min-h-11", "max-docked:min-w-11"},
			notClass: []string{"touch:min-h-11", "touch:min-w-11"},
		},
		{
			_name:    "md size, with the compact floor",
			in:       IconProps{Size: IconSizeMd},
			contains: []string{"size-8", "max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			_name:    "sm size, with the compact floor",
			in:       IconProps{Size: IconSizeSm},
			contains: []string{"size-7", "max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			_name:    "xs size, with the compact floor",
			in:       IconProps{Size: IconSizeXs},
			contains: []string{"size-6", "max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			// Size is required, so an unset one paints no box rather than
			// quietly falling back to whichever size happened to be the default.
			_name:    "an unset size emits no box and no floor",
			in:       IconProps{},
			notClass: []string{"size-6", "size-7", "size-8", "size-9", "max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			// size-* and min-* are separate merge groups: a caller's size
			// replaces the component's, and the floor stays beside it.
			_name:    "caller classes win over the size and keep the floor",
			in:       IconProps{Class: "size-4", Size: IconSizeLg},
			contains: []string{"size-4", "max-docked:min-h-11", "max-docked:min-w-11"},
			notClass: []string{"size-9"},
		},
		{
			_name:    "a caller that must stay smaller lowers the floor itself",
			in:       IconProps{Class: "max-docked:min-h-0 max-docked:min-w-0", Size: IconSizeMd},
			contains: []string{"max-docked:min-h-0", "max-docked:min-w-0"},
			notClass: []string{"max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			_name:    "href renders an anchor",
			in:       IconProps{Href: "/tasks", Size: IconSizeLg},
			contains: []string{"<a", `href="/tasks"`},
			notIn:    []string{"<button"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			r.NoError(ButtonIcon(tt.in).Render(context.Background(), &buf))

			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, want := range tt.notIn {
				a.NotContains(out, want)
			}

			classes := renderedClasses(out)
			for _, want := range tt.notClass {
				a.NotContains(classes, want)
			}
		})
	}
}

// TestButtonIconChildren guards the escape hatch for a glyph with no
// semantic name: with Icon unset the children draw inside the button, with a
// tooltip around it or without.
func TestButtonIconChildren(t *testing.T) {
	tests := []struct {
		_name string
		in    IconProps
	}{
		{_name: "children draw without a tooltip", in: IconProps{Size: IconSizeMd}},
		{_name: "children draw inside a tooltip", in: IconProps{Size: IconSizeMd, Tooltip: "Attach"}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			glyph := templ.Raw(`<svg data-glyph></svg>`)
			r.NoError(ButtonIcon(tt.in).Render(templ.WithChildren(context.Background(), glyph), &buf))

			a.Regexp(`<button[^>]*data-slot="button-icon"[^>]*>\s*<svg data-glyph></svg>\s*</button>`, buf.String())
		})
	}
}

// TestButtonIconStates covers a stateful button: every state's glyph renders,
// tagged with its name and label, and only the current state's glyph, label
// and tooltip show. button_state.ts moves between states by the same marks, so
// these are what it reads and writes.
func TestButtonIconStates(t *testing.T) {
	type glyph struct {
		Hidden bool
		Label  string
		Name   string
	}
	type out struct {
		AriaLabel string
		Glyphs    []glyph
		Popup     string
		State     string
	}
	three := []IconState{
		{Icon: "show", Label: "Show password", Name: "hidden"},
		{Icon: "hide", Label: "Hide password", Name: "shown"},
		{Icon: "info", Label: "Explain", Name: "help"},
	}
	glyphs := func(current string) []glyph {
		var out []glyph
		for _, s := range three {
			out = append(out, glyph{Hidden: s.Name != current, Label: s.Label, Name: s.Name})
		}
		return out
	}
	tests := []struct {
		_name string
		in    IconProps
		out   out
	}{
		{_name: "no State starts in the first state", in: IconProps{Size: IconSizeMd, States: three}, out: out{AriaLabel: "Show password", Glyphs: glyphs("hidden"), Popup: "Show password", State: "hidden"}},
		{_name: "State picks the state to start in", in: IconProps{Size: IconSizeMd, State: "help", States: three}, out: out{AriaLabel: "Explain", Glyphs: glyphs("help"), Popup: "Explain", State: "help"}},
		{_name: "a State no state is called falls back to the first", in: IconProps{Size: IconSizeMd, State: "gone", States: three}, out: out{AriaLabel: "Show password", Glyphs: glyphs("hidden"), Popup: "Show password", State: "hidden"}},
		{_name: "a state's label replaces Tooltip", in: IconProps{Size: IconSizeMd, State: "shown", States: three, Tooltip: "Ignored"}, out: out{AriaLabel: "Hide password", Glyphs: glyphs("shown"), Popup: "Hide password", State: "shown"}},
		{_name: "a state's label replaces a caller's aria-label", in: IconProps{Attributes: templ.Attributes{"aria-label": "Ignored"}, Size: IconSizeMd, State: "shown", States: three}, out: out{AriaLabel: "Hide password", Glyphs: glyphs("shown"), Popup: "Hide password", State: "shown"}},
	}
	first := func(re, s string) string {
		m := regexp.MustCompile(re).FindStringSubmatch(s)
		if len(m) < 2 {
			return ""
		}
		return m[1]
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			r.NoError(ButtonIcon(tt.in).Render(context.Background(), &buf))
			html := buf.String()

			got := out{
				AriaLabel: first(`aria-label="([^"]*)"`, html),
				Popup:     first(`data-slot="tooltip-popup"[^>]*>([^<]*)<`, html),
				State:     first(`data-state="([^"]*)"`, html),
			}
			for _, m := range regexp.MustCompile(`<span data-slot="button-icon-state" data-name="([^"]*)" data-label="([^"]*)"( hidden)?>`).FindAllStringSubmatch(html, -1) {
				got.Glyphs = append(got.Glyphs, glyph{Hidden: m[3] != "", Label: m[2], Name: m[1]})
			}
			a.Equal(tt.out, got)
			a.Equal(len(tt.in.States), strings.Count(html, "<svg"), "every state draws its glyph")
		})
	}
}
