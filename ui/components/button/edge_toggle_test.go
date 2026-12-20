package button

import (
	"bytes"
	"context"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEdgeToggle(t *testing.T) {
	tests := []struct {
		_name    string
		in       EdgeToggleProps
		contains []string
		notIn    []string
	}{
		{
			_name: "right edge toggle announces itself collapsed",
			in:    EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{
				`type="button"`,
				`data-slot="edge-toggle"`,
				`data-edge="right"`,
				`aria-expanded="false"`,
				`aria-label="Open chat"`,
				"right-0",
				"squircle-l-lg",
				"border-r-0",
			},
			notIn: []string{`aria-expanded="true"`, "squircle-r-lg"},
		},
		{
			_name: "left edge toggle mirrors its corner",
			in:    EdgeToggleProps{Edge: EdgeLeft, Label: "Open chat", Text: "Chat"},
			contains: []string{
				`data-edge="left"`,
				"left-0",
				"squircle-r-lg",
				"border-l-0",
			},
			notIn: []string{"squircle-l-lg"},
		},
		{
			_name:    "expanded toggle says so",
			in:       EdgeToggleProps{Edge: EdgeRight, Expanded: true, Label: "Close chat", Text: "Chat"},
			contains: []string{`aria-expanded="true"`, `aria-label="Close chat"`},
		},
		{
			_name:    "caller class and attributes merge in",
			in:       EdgeToggleProps{Attributes: templ.Attributes{"data-chat-rail-toggle": true}, Class: "z-[80]", Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{"data-chat-rail-toggle", "z-[80]"},
		},
		{
			_name:    "default variant wears Button's default fill: its utility and the paint classes that read it",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat", Variant: EdgeVariantDefault},
			contains: []string{"button-variant-default", "bg-(--button-bg)", "text-(--button-fg)", "hover:bg-(--button-bg-hover)"},
			notIn:    []string{"button-variant-secondary", "bg-primary"},
		},
		{
			_name:    "secondary variant wears Button's secondary fill",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat", Variant: EdgeVariantSecondary},
			contains: []string{"button-variant-secondary", "bg-(--button-bg)"},
			notIn:    []string{"button-variant-default", "bg-secondary"},
		},
		{
			_name:    "zero-value variant renders the same fill as an explicit default",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{"button-variant-default"},
			notIn:    []string{"button-variant-secondary"},
		},
		{
			_name:    "an untyped string that is not one of its two variants falls back to the default fill",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat", Variant: "ghost"},
			contains: []string{"button-variant-default"},
			notIn:    []string{"button-variant-ghost"},
		},
		{
			_name:    "an untyped string naming another Button variant takes the default fill, not that variant's",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat", Variant: "destructive"},
			contains: []string{"button-variant-default"},
			notIn:    []string{"button-variant-destructive"},
		},
		{
			_name:    "height and floor come from the pill tokens, width from the edge toggle's",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{"h-pill", "bottom-baseline", "min-w-edge-toggle", "aria-expanded:w-edge-toggle"},
			notIn:    []string{"size-pill", "size-9", "bottom-6"},
		},
		{
			_name:    "geometry shadow beats the delegated variant shadow",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{"shadow-md"},
			notIn:    []string{"shadow-(--button-shadow)"},
		},
		{
			_name: "a collapsed toggle shows its icon then its text, an expanded one the chevron, following aria-expanded",
			in:    EdgeToggleProps{Edge: EdgeRight, Icon: icons.Chat, Label: "Open chat", Text: "Chat"},
			contains: []string{
				`<span class="flex items-center gap-1.5 group-aria-expanded/edge-toggle:hidden" data-slot="edge-toggle-name"><svg`,
				`<path d="M7 11h10" />`,
				`<span class="type-body-200-medium whitespace-nowrap" data-slot="edge-toggle-text">Chat</span></span>`,
				`<span class="hidden group-aria-expanded/edge-toggle:flex" data-slot="edge-toggle-glyph">`,
			},
		},
		{
			_name:    "no icon, text alone",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{`data-slot="edge-toggle-name"><span class="type-body-200-medium whitespace-nowrap" data-slot="edge-toggle-text">Chat</span>`},
		},
		{
			_name:    "a right edge toggle's chevron points right, the way the panel leaves",
			in:       EdgeToggleProps{Edge: EdgeRight, Expanded: true, Label: "Close chat", Text: "Chat"},
			contains: []string{`<path d="m9 18 6-6-6-6" />`},
			notIn:    []string{`<path d="m15 18-6-6 6-6" />`},
		},
		{
			_name:    "a left edge toggle's chevron points left",
			in:       EdgeToggleProps{Edge: EdgeLeft, Expanded: true, Label: "Close chat", Text: "Chat"},
			contains: []string{`<path d="m15 18-6-6 6-6" />`},
			notIn:    []string{`<path d="m9 18 6-6-6-6" />`},
		},
		{
			_name:    "a right edge toggle's label ends the page's entry padding in from the edge, past a one-step overhang",
			in:       EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{"-mr-1", "pr-4", "group-aria-[expanded=false]/edge-toggle:pr-[calc(var(--entry-list-p-r)+var(--spacing))]", "[clip-path:inset(-1rem_0_-1rem_-1rem)]"},
			notIn:    []string{"-ml-1"},
		},
		{
			_name:    "a left edge toggle mirrors the padding and overhang",
			in:       EdgeToggleProps{Edge: EdgeLeft, Label: "Open chat", Text: "Chat"},
			contains: []string{"-ml-1", "pl-4", "group-aria-[expanded=false]/edge-toggle:pl-[calc(var(--entry-list-p-l)+var(--spacing))]", "[clip-path:inset(-1rem_-1rem_-1rem_0)]"},
			notIn:    []string{"-mr-1"},
		},
		{
			_name:    "a badge draws in the surface's upper-right corner and describes the toggle",
			in:       EdgeToggleProps{Badge: templ.Raw(`<i data-test-badge></i>`), Edge: EdgeRight, ID: "rail-toggle", Label: "Open chat", Text: "Chat"},
			contains: []string{`aria-describedby="rail-toggle-badge"`, `<span id="rail-toggle-badge" class="`, `data-slot="edge-toggle-badge"><i data-test-badge></i></span></span></button>`, "top-1", "right-2"},
			notIn:    []string{"right-1"},
		},
		{
			_name:    "a left toggle's badge sits one step nearer its unclipped corner",
			in:       EdgeToggleProps{Badge: templ.Raw(`<i data-test-badge></i>`), Edge: EdgeLeft, ID: "rail-toggle", Label: "Open chat", Text: "Chat"},
			contains: []string{`data-slot="edge-toggle-badge"`, "right-1"},
			notIn:    []string{"right-2"},
		},
		{
			_name:    "an expanded toggle keeps its badge beside the chevron",
			in:       EdgeToggleProps{Badge: templ.Raw(`<i data-test-badge></i>`), Edge: EdgeRight, Expanded: true, ID: "rail-toggle", Label: "Close chat", Text: "Chat"},
			contains: []string{`aria-expanded="true"`, `data-slot="edge-toggle-badge"><i data-test-badge></i></span>`, `<path d="m9 18 6-6-6-6" />`},
		},
		{
			_name:    "a badge without an id draws but describes nothing",
			in:       EdgeToggleProps{Badge: templ.Raw(`<i data-test-badge></i>`), Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			contains: []string{`data-slot="edge-toggle-badge"`, "<i data-test-badge></i>"},
			notIn:    []string{"aria-describedby", `id="-badge"`},
		},
		{
			_name: "no badge, no badge markup",
			in:    EdgeToggleProps{Edge: EdgeRight, ID: "rail-toggle", Label: "Open chat", Text: "Chat"},
			notIn: []string{"edge-toggle-badge", "aria-describedby", "rail-toggle-badge"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(EdgeToggle(tt.in).Render(context.Background(), &buf))
			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}

// TestEdgeToggleMotion reads each moving part's own class list, since the
// same translate utility on the surface or on the content is a different
// motion: the surface is the whole tab, the content only its label or glyph.
func TestEdgeToggleMotion(t *testing.T) {
	const (
		closedHoverLeft  = "group-aria-[expanded=false]/edge-toggle:group-hover/edge-toggle:-translate-x-1"
		closedHoverRight = "group-aria-[expanded=false]/edge-toggle:group-hover/edge-toggle:translate-x-1"
		closedFocusLeft  = "group-aria-[expanded=false]/edge-toggle:group-focus-visible/edge-toggle:-translate-x-1"
		openHoverLeft    = "group-aria-expanded/edge-toggle:group-hover/edge-toggle:-translate-x-1"
		openHoverRight   = "group-aria-expanded/edge-toggle:group-hover/edge-toggle:translate-x-1"
		openFocusRight   = "group-aria-expanded/edge-toggle:group-focus-visible/edge-toggle:translate-x-1"
	)
	tests := []struct {
		_name string
		in    EdgeToggleProps
		out   map[string][]string
	}{
		{
			_name: "a closed right toggle's whole surface slides out left, an open one's chevron alone leans right",
			in:    EdgeToggleProps{Edge: EdgeRight, Label: "Open chat", Text: "Chat"},
			out: map[string][]string{
				"edge-toggle-content": {openFocusRight, openHoverRight},
				"edge-toggle-surface": {closedFocusLeft, closedHoverLeft},
			},
		},
		{
			_name: "a left toggle mirrors both",
			in:    EdgeToggleProps{Edge: EdgeLeft, Label: "Open chat", Text: "Chat"},
			out: map[string][]string{
				"edge-toggle-content": {"group-aria-expanded/edge-toggle:group-focus-visible/edge-toggle:-translate-x-1", openHoverLeft},
				"edge-toggle-surface": {"group-aria-[expanded=false]/edge-toggle:group-focus-visible/edge-toggle:translate-x-1", closedHoverRight},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(EdgeToggle(tt.in).Render(context.Background(), &buf))
			out := map[string][]string{}
			for slot := range tt.out {
				m := regexp.MustCompile(`class="([^"]*)" data-slot="` + slot + `"`).FindStringSubmatch(buf.String())
				r.Len(m, 2, slot)
				for _, c := range strings.Fields(m[1]) {
					if strings.Contains(c, "translate-x") {
						out[slot] = append(out[slot], c)
					}
				}
				sort.Strings(out[slot])
			}
			a.Equal(tt.out, out)
		})
	}
}
