package toolbar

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

func TestItem(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	children := templ.Raw(`<button type="button">Bold</button>`)
	r.NoError(Item().Render(templ.WithChildren(context.Background(), children), &buf))

	html := buf.String()
	a.Contains(html, `data-toolbar-item`)
	// display:contents, so the control it wraps stays a flex item of the strip
	// and nothing moves by being marked.
	a.Contains(html, `class="contents"`)
	a.Contains(html, `<button type="button">Bold</button>`)
	// The marker says what belongs to the strip. Everything the pattern needs
	// beyond that -- role, the roving tabindex -- is the script's, because only
	// it can count the controls and only it can deliver the single tab stop.
	a.NotContains(html, `tabindex`)
}

func TestButton(t *testing.T) {
	tests := []struct {
		_name    string
		in       ButtonProps
		contains []string
		notIn    []string
	}{
		{
			_name: "is a tool button that belongs to the strip",
			in:    ButtonProps{Icon: icons.Bold, Label: "Bold"},
			contains: []string{
				`data-toolbar-item`,
				`data-slot="button-tool"`,
				// The label is both things an icon alone has neither of.
				`aria-label="Bold"`,
				`Bold`,
			},
			// An action, so nothing claims it has an on state. The attribute,
			// not the word: the pressed styling is a Tailwind variant and its
			// class name carries it either way.
			notIn: []string{`aria-pressed=`},
		},
		{
			_name: "says when it is a toggle rather than an action",
			in:    ButtonProps{Icon: icons.Bold, Label: "Bold", Toggle: true},
			// Rendered false rather than left off: a screen reader hears a
			// toggle before anyone has touched the editor, and the pressed
			// style has the attribute it keys on.
			contains: []string{`aria-pressed="false"`},
		},
		{
			_name: "carries the caller's attributes onto the control",
			in: ButtonProps{
				Attributes: templ.Attributes{"data-editor-cmd": "bold"},
				Icon:       icons.Bold,
				Label:      "Bold",
			},
			contains: []string{`data-editor-cmd="bold"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Button(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}

func TestButtonTakesALabelBesideItsGlyph(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	children := templ.Raw(`<span>Templates</span>`)
	props := ButtonProps{Icon: icons.Templates, Label: "Templates"}
	r.NoError(Button(props).Render(templ.WithChildren(context.Background(), children), &buf))

	html := buf.String()
	a.Contains(html, `<span>Templates</span>`)
	a.Less(strings.Index(html, "svg"), strings.Index(html, "<span>Templates</span>"), "the glyph draws before the words")
}

func TestUnwrapped(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		out   []string
	}{
		{
			_name: "says nothing about a strip whose controls are all wrapped",
			in: `<div data-toolbar>
				<span data-toolbar-item><button aria-label="Bold"></button></span>
				<span data-toolbar-item><a href="/x" aria-label="Open"></a></span>
			</div>`,
		},
		{
			_name: "names a control no item wraps",
			in: `<div data-toolbar>
				<span data-toolbar-item><button aria-label="Bold"></button></span>
				<button aria-label="Remind"></button>
			</div>`,
			out: []string{`button[aria-label="Remind"]`},
		},
		{
			_name: "finds one nested inside something else in the strip",
			in: `<div data-toolbar>
				<span class="badges"><button aria-label="More labels"></button></span>
			</div>`,
			out: []string{`button[aria-label="More labels"]`},
		},
		{
			_name: "leaves a popover's own controls alone",
			in: `<div data-toolbar>
				<span data-toolbar-item>
					<button aria-label="Labels"></button>
					<div popover><button aria-label="Apply"></button></div>
				</span>
			</div>`,
		},
		{
			_name: "counts summary, which is focusable and matches no obvious tag",
			in:    `<div data-toolbar><details><summary aria-label="Labels"></summary></details></div>`,
			out:   []string{`summary[aria-label="Labels"]`},
		},
		{
			_name: "leaves an anchor with no href, which cannot take focus",
			in:    `<div data-toolbar><a aria-label="Nothing"></a></div>`,
		},
		{
			_name: "says nothing about controls outside any strip",
			in:    `<div><button aria-label="Send"></button></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			out, err := Unwrapped(tt.in)
			r.NoError(err)
			a.Equal(tt.out, out)
		})
	}
}
