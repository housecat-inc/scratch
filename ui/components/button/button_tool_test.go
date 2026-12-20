package button

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestButtonTool(t *testing.T) {
	tests := []struct {
		_name    string
		in       ToolProps
		contains []string
		notIn    []string
	}{
		{
			_name:    "its own slot keeps it apart from the other two buttons",
			in:       ToolProps{Icon: icons.Bold},
			contains: []string{`data-slot="button-tool"`},
		},
		{
			// Square-ish and quiet, which is what makes a run of them read as
			// one instrument rather than a row of separate controls: the pill
			// belongs to Button and the circle to ButtonIcon.
			_name:    "is a quiet square, not a pill or a circle",
			in:       ToolProps{Icon: icons.Bold},
			contains: []string{"squircle-sm", "h-7", "min-w-7", "text-muted-foreground", "hover:bg-ghost-hover"},
			notIn:    []string{"squircle-full", "bg-primary", "border"},
		},
		{
			// 28px at docked width, and the 44px a
			// fingertip needs below docked; a label still
			// widens it past either.
			_name:    "keeps a 44px floor below docked",
			in:       ToolProps{Icon: icons.Bold},
			contains: []string{"max-docked:min-h-11", "max-docked:min-w-11"},
		},
		{
			// The only button with a pressed look, and it keys off the
			// attribute a screen reader reads rather than a class beside it.
			_name:    "paints pressed from aria-pressed",
			in:       ToolProps{Icon: icons.Bold},
			contains: []string{"aria-pressed:bg-muted", "aria-pressed:text-foreground"},
		},
		{
			_name:    "a toggle announces itself as one before anything sets it",
			in:       ToolProps{Icon: icons.Bold, Toggle: true},
			contains: []string{`aria-pressed="false"`},
		},
		{
			_name: "an action gets no pressed state to misreport",
			in:    ToolProps{Icon: icons.Link},
			notIn: []string{`aria-pressed=`},
		},
		{
			_name:    "a tooltip labels the button it has no words for",
			in:       ToolProps{Icon: icons.Bold, Tooltip: "Bold"},
			contains: []string{`aria-label="Bold"`, `data-slot="tooltip"`},
		},
		{
			_name: "a caller's own aria-label wins over the tooltip's words",
			in: ToolProps{
				Attributes: templ.Attributes{"aria-label": "Bold (Ctrl+B)"},
				Icon:       icons.Bold,
				Tooltip:    "Bold",
			},
			contains: []string{`aria-label="Bold (Ctrl+B)"`},
		},
		{
			_name: "no tooltip, no wrapper",
			in:    ToolProps{Icon: icons.Bold},
			notIn: []string{`data-slot="tooltip"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(ButtonTool(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}

// Both, and in that order: the glyph says what the tool does at a glance and
// the words say it outright, which is the shape the templates picker wants and
// neither of the other two buttons offers.
func TestButtonToolDrawsAnIconAndChildren(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	children := templ.Raw(`<span>Templates</span>`)
	ctx := templ.WithChildren(context.Background(), children)
	r.NoError(ButtonTool(ToolProps{Icon: icons.Templates}).Render(ctx, &buf))

	html := buf.String()
	a.Contains(html, "<svg")
	a.Contains(html, `<span>Templates</span>`)
	a.Less(strings.Index(html, "<svg"), strings.Index(html, "<span>Templates</span>"))
}

func TestButtonToolWithoutAnIconIsJustItsChildren(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	children := templ.Raw(`<span>Templates</span>`)
	ctx := templ.WithChildren(context.Background(), children)
	r.NoError(ButtonTool(ToolProps{}).Render(ctx, &buf))

	html := buf.String()
	a.Contains(html, `<span>Templates</span>`)
	a.NotContains(html, "<svg")
}
