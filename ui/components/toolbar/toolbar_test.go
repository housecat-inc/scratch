package toolbar

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolbar(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "marks the container for the delegated script and names it",
			in:    Props{Label: "Formatting"},
			contains: []string{
				// The script's hook is an attribute of its own, so a caller may
				// name the slot whatever its screen calls it.
				`data-toolbar`,
				`data-slot="toolbar"`,
				`aria-label="Formatting"`,
				// Its own Tailwind, so the component needs no stylesheet to
				// look like a row of controls anywhere it is used.
				`flex`,
				`flex-wrap`,
				`items-center`,
				`gap-0`,
			},
			// role and the roving tabindex arrive together, from toolbar.ts.
			// Emitting role="toolbar" here would promise a single tab stop that
			// only the script delivers, and the script is also the only thing
			// that can count the controls APG's three-control floor asks about.
			notIn: []string{`role="toolbar"`, `tabindex`},
		},
		{
			_name:    "turns the arrow keys vertical on request",
			in:       Props{Label: "Actions", Orientation: OrientationVertical},
			contains: []string{`data-orientation="vertical"`, `flex-col`},
		},
		{
			_name: "leaves a horizontal toolbar's orientation implicit",
			in:    Props{Label: "Actions"},
			notIn: []string{`data-orientation`},
		},
		{
			_name: "takes the caller's slot name without leaving two of them",
			in:    Props{Label: "Actions", Slot: "gm-reader-toolbar"},
			contains: []string{
				`data-toolbar`,
				`data-slot="gm-reader-toolbar"`,
			},
			// A duplicate attribute is not an error in HTML, it is silently
			// dropped -- so the caller's selector would find nothing and the
			// rendered string would still look right in a test.
			notIn: []string{`data-slot="toolbar"`},
		},
		{
			_name: "passes class and attributes to the container",
			in:    Props{Attributes: templ.Attributes{"data-x": "1"}, Class: "custom-strip", Label: "Formatting"},
			contains: []string{
				`data-x="1"`,
				`custom-strip`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Toolbar(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}

func TestToolbarRendersChildren(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	children := templ.Raw(`<button type="button">Bold</button>`)
	r.NoError(Toolbar(Props{Label: "Formatting"}).Render(templ.WithChildren(context.Background(), children), &buf))
	a.Contains(buf.String(), `<button type="button">Bold</button>`)
}

func TestSeparator(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	r.NoError(Separator(SeparatorProps{}).Render(context.Background(), &buf))
	// Vertical rule between two horizontal controls, and never a stop on the
	// way past: the script walks focusable items, and this is not one.
	a.Contains(buf.String(), `role="separator"`)
	a.Contains(buf.String(), `aria-orientation="vertical"`)
	// Drawn in Tailwind rather than borrowed from a stylesheet: a 1px rule the
	// height of a 28px button, on the same token the old toolbar separator used.
	a.Contains(buf.String(), `w-px`)
	a.Contains(buf.String(), `h-5`)
	a.Contains(buf.String(), `bg-border`)
	a.NotContains(buf.String(), `tabindex`)
}

// A container carrying two data-slot attributes renders without complaint and
// answers to the first, which is how the reader toolbar briefly stopped being
// findable by the one selector that looks for it.
func TestToolbarHasOneSlot(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	r.NoError(Toolbar(Props{Label: "Actions", Slot: "gm-reader-toolbar"}).Render(context.Background(), &buf))
	a.Equal(1, strings.Count(buf.String(), "data-slot="))
}
