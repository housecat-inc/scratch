package tooltip

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func child() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<button>child</button>")
		return err
	})
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(templ.WithChildren(context.Background(), child()), &buf))
	return buf.String()
}

func TestTooltip(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "composes root, trigger, positioner and popup around its child",
			in:    Props{Text: "Copy email"},
			contains: []string{
				`data-slot="tooltip"`,
				`data-slot="tooltip-trigger"`,
				`<button>child</button>`,
				`popover="manual"`,
				`data-slot="tooltip-positioner"`,
				`data-side="top"`,
				`data-align="center"`,
				`role="tooltip"`,
				`data-slot="tooltip-popup"`,
				`>Copy email</span>`,
				`data-starting-style:opacity-0`,
				`data-ending-style:opacity-0`,
			},
			notIn: []string{`data-delay`, `data-default-open`, `data-disabled`, `absolute`},
		},
		{
			_name:    "sits on the chosen side and alignment",
			in:       Props{Align: AlignEnd, Side: SideBottom, Text: "Below"},
			contains: []string{`data-side="bottom"`, `data-align="end"`, `>Below</span>`},
		},
		{
			_name: "passes class and attributes to the root",
			in:    Props{Attributes: templ.Attributes{"data-x": "1"}, Class: "shrink-0", Text: "T"},
			contains: []string{
				`data-x="1"`,
				`shrink-0`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Tooltip(tt.in))
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(out, unwanted)
			}
		})
	}
}

func TestRoot(t *testing.T) {
	tests := []struct {
		_name    string
		in       RootProps
		contains []string
		notIn    []string
	}{
		{
			_name:    "has no box of its own",
			in:       RootProps{},
			contains: []string{`class="contents"`, `data-slot="tooltip"`},
			notIn:    []string{`data-default-open`, `data-disabled`, `data-delay`},
		},
		{
			_name:    "marks itself for the script to open and to skip",
			in:       RootProps{DefaultOpen: true, Disabled: true},
			contains: []string{`data-default-open`, `data-disabled`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Root(tt.in))
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(out, unwanted)
			}
		})
	}
}

func TestPositioner(t *testing.T) {
	tests := []struct {
		_name    string
		in       PositionerProps
		contains []string
		notIn    []string
	}{
		{
			_name:    "defaults to top centre with no offsets written",
			in:       PositionerProps{},
			contains: []string{`popover="manual"`, `data-side="top"`, `data-align="center"`, `pointer-events-none`, `inset-auto`},
			notIn:    []string{`data-side-offset`, `data-align-offset`, `data-collision-padding`, `block`},
		},
		{
			_name: "writes every offset it is given",
			in:    PositionerProps{Align: AlignStart, AlignOffset: 4, CollisionPadding: 8, Side: SideRight, SideOffset: 10},
			contains: []string{
				`data-side="right"`,
				`data-align="start"`,
				`data-side-offset="10"`,
				`data-align-offset="4"`,
				`data-collision-padding="8"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Positioner(tt.in))
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(out, unwanted)
			}
		})
	}
}

func TestPopup(t *testing.T) {
	a := assert.New(t)
	out := render(t, Popup(PopupProps{Attributes: templ.Attributes{"data-variant": "filled"}, Class: "whitespace-normal"}))
	a.Contains(out, `role="tooltip"`)
	a.Contains(out, `data-slot="tooltip-popup"`)
	a.Contains(out, `data-variant="filled"`)
	a.Contains(out, `whitespace-normal`)
	a.NotContains(out, `whitespace-nowrap`)
}

// TestTooltipEmptyText pins the half of the empty-tooltip rule this package
// owns, which is none of it: the parts render whatever the text, so a label
// written into the popup after the page is running has somewhere to land.
// Refusing to open one with nothing in it belongs to tooltip.ts, where the
// text is known as it stands rather than as it was rendered, and is covered by
// TestTooltipNeverOpensEmpty.
func TestTooltipEmptyText(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
	}{
		{_name: "no text still renders the parts", in: Props{}},
		{_name: "whitespace still renders the parts", in: Props{Text: "   "}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Tooltip(tt.in))
			a.Contains(out, `data-slot="tooltip"`)
			a.Contains(out, `data-slot="tooltip-trigger"`)
			a.Contains(out, `popover="manual"`)
			a.Contains(out, `data-slot="tooltip-popup"`)
			a.Contains(out, `<button>child</button>`)
		})
	}
}
