package inputpill

import (
	"bytes"
	"context"
	"html"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(context.Background(), &buf))
	return buf.String()
}

func child(html string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, html)
		return err
	})
}

func TestInputPill(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "shell is a form sized and cornered by the pill tokens",
			in:    Props{},
			contains: []string{
				`<form data-slot="input-pill"`,
				"min-h-pill",
				"squircle-pill",
				"items-end",
				"border",
				"border-border",
				"focus-within:border-[color-mix(in_srgb,var(--primary)_45%,var(--border))]",
				"bg-popover",
				`<i data-child></i></form>`,
			},
			notIn: []string{"rounded-full", "rounded-pill", "p-", "px-", "py-"},
		},
		{
			_name:    "search leads with a decorative magnifier on a muted surface",
			in:       Props{Variant: VariantSearch},
			contains: []string{`data-variant="search"`, `<span data-slot="input-pill-search" aria-hidden="true"`, "h-10", "bg-muted", "border-transparent", "focus-within:border-ring"},
			notIn:    []string{"bg-popover", "min-h-pill", "shadow-[", "items-end", "<button", `type="submit"`, "tabindex"},
		},
		{
			_name:    "slot, class and attributes come from the caller",
			in:       Props{Attributes: templ.Attributes{"data-more-tools-command": true}, Class: "flex-wrap", Slot: "prompt-input"},
			contains: []string{`data-slot="prompt-input"`, "flex-wrap", "data-more-tools-command"},
			notIn:    []string{`data-slot="input-pill"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderWithChildren(t, InputPill(tt.in), `<i data-child></i>`)
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			class := classOf(out)
			for _, not := range tt.notIn {
				if strings.HasSuffix(not, "-") {
					for _, token := range strings.Fields(class) {
						a.False(strings.HasPrefix(token, not), "shell carries %q", token)
					}
					continue
				}
				a.NotContains(out, not)
			}
		})
	}
}

func TestField(t *testing.T) {
	tests := []struct {
		_name    string
		in       FieldProps
		contains []string
		notIn    []string
	}{
		{
			_name:    "single line is an input",
			in:       FieldProps{Attributes: templ.Attributes{"data-more-tools-input": true, "placeholder": "Ask"}},
			contains: []string{`<input data-slot="input-pill-field"`, "data-more-tools-input", `placeholder="Ask"`, "self-stretch", "pl-3", "py-2", "type-body-200"},
			notIn:    []string{"<textarea", "value="},
		},
		{
			_name:    "multiline is a textarea holding the value",
			in:       FieldProps{Multiline: true, Value: "hello"},
			contains: []string{`<textarea data-slot="input-pill-field"`, ">hello</textarea>", "resize-none"},
			notIn:    []string{"<input"},
		},
		{
			_name:    "single line carries its value as an attribute",
			in:       FieldProps{Value: "hello"},
			contains: []string{`value="hello"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Field(tt.in))
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}

func TestActions(t *testing.T) {
	tests := []struct {
		_name    string
		in       ActionsProps
		contains []string
	}{
		{
			_name:    "controls sit inset by the pill inset",
			in:       ActionsProps{},
			contains: []string{`<div data-slot="input-pill-actions"`, "p-pill-inset", "shrink-0", `<i data-child></i></div>`},
		},
		{
			_name:    "caller class and attributes merge in",
			in:       ActionsProps{Attributes: templ.Attributes{"data-x": true}, Class: "order-2"},
			contains: []string{"order-2", "data-x", "p-pill-inset"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderWithChildren(t, Actions(tt.in), `<i data-child></i>`)
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
		})
	}
}

func TestStackAndBelow(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notClass []string
		notIn    []string
	}{
		{
			_name:    "stack is a grid first column that takes the row's free width",
			in:       Stack(),
			contains: []string{`<div data-slot="input-pill-stack"`, "grid", "flex-1", "min-w-0", "self-stretch", `<i data-child></i></div>`},
			notIn:    []string{"flex-col"},
		},
		{
			_name:    "below starts at the text inset and insets the rest like actions",
			in:       Below(),
			contains: []string{`<div data-slot="input-pill-below"`, "pl-3", "py-pill-inset", "pr-pill-inset", "items-center", `<i data-child></i></div>`},
			notClass: []string{"p-pill-inset"},
		},
		{
			_name:    "caller class and attributes merge in",
			in:       Below(BelowProps{Attributes: templ.Attributes{"data-x": true}, Class: "gap-2"}),
			contains: []string{"gap-2", "data-x", "py-pill-inset"},
			notIn:    []string{"gap-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderWithChildren(t, tt.in, `<i data-child></i>`)
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notClass {
				a.NotContains(strings.Fields(classOf(out)), not)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}

// TestFieldReachesUnderTheControls guards the classes that make a press
// anywhere in a multiline pill focus its textarea: the textarea reaches
// under the controls with a cancelled border and padding, the shell clips
// that reach at its edge, and the control rows sit above it and let presses
// on their empty box fall through. The single-line palette field keeps its
// own box, and in a search pill reaches back under the magnifier instead.
func TestFieldReachesUnderTheControls(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a textarea reaches right under the controls",
			in:       Field(FieldProps{Multiline: true}),
			contains: []string{"border-r-[100vw]", "-me-[100vw]", "border-transparent"},
		},
		{
			_name: "a single-line input keeps its own box",
			in:    Field(),
			notIn: []string{"100vw", "border-transparent"},
		},
		{
			_name:    "in a search pill the field reaches back under the magnifier and starts its text past it",
			in:       Field(),
			contains: []string{"group-data-[variant=search]/input-pill:-ml-9", "group-data-[variant=search]/input-pill:pl-9"},
		},
		{
			_name:    "the shell clips a textarea's reach at its edge",
			in:       InputPill(),
			contains: []string{"has-[textarea]:overflow-clip"},
		},
		{
			_name:    "a stack reaches its field down under the below row by the row's control height",
			in:       Stack(),
			contains: []string{"*:data-[slot=input-pill-field]:-mb-[calc(var(--input-pill-below-control,var(--spacing-pill-control))+2*var(--spacing-pill-inset))]", "*:data-[slot=input-pill-field]:pb-[calc(var(--input-pill-below-control,var(--spacing-pill-control))+2*var(--spacing-pill-inset)+var(--spacing)*2)]"},
		},
		{
			_name:    "an extra-small control in the below row shortens the reach to 24px",
			in:       Stack(),
			contains: []string{"has-[>[data-slot=input-pill-below]_[data-size=xs]]:[--input-pill-below-control:calc(var(--spacing)*6)]"},
		},
		{
			_name:    "actions sit above the field and pass presses on their empty box through",
			in:       Actions(),
			contains: []string{"relative", "z-10", "pointer-events-none", "*:pointer-events-auto"},
		},
		{
			_name:    "below sits above the field and passes presses on its empty box through",
			in:       Below(),
			contains: []string{"relative", "z-10", "pointer-events-none", "*:pointer-events-auto"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderWithChildren(t, tt.in, "")
			for _, want := range tt.contains {
				a.Contains(strings.Fields(classOf(out)), want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}

// TestControlClassesReplaceAButtonsSize guards why ControlHeight and
// ControlSize are arbitrary values: merged after a Button's or ButtonIcon's
// own size, they have to replace it rather than sit beside it.
func TestControlClassesReplaceAButtonsSize(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   []string
	}{
		{_name: "control height replaces a button's own height", in: []string{"h-[var(--button-h)] px-[var(--button-px)]", ControlHeight}, out: []string{"h-[var(--spacing-pill-control)]", "px-[var(--button-px)]"}},
		{_name: "control size replaces an icon button's size-8 and lowers its touch floor", in: []string{"size-8 max-docked:min-h-11 max-docked:min-w-11", ControlSize}, out: []string{"size-[var(--spacing-pill-control)]", "max-docked:min-h-0", "max-docked:min-w-0"}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := strings.Fields(utils.TwMerge(tt.in...))
			a.ElementsMatch(tt.out, out)
		})
	}
}

// TestTextInsetIsShared guards that the Below row starts where the Field's
// text does, from one constant, so the first control under the field stays in
// line with the text above it.
func TestTextInsetIsShared(t *testing.T) {
	tests := []struct {
		_name string
		in    templ.Component
		out   bool
	}{
		{_name: "single-line field", in: Field(), out: true},
		{_name: "multiline field", in: Field(FieldProps{Multiline: true}), out: true},
		{_name: "below", in: Below(), out: true},
		{_name: "actions keep the pill inset", in: Actions(), out: false},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderWithChildren(t, tt.in, "")
			a.Equal(tt.out, slices.Contains(strings.Fields(classOf(out)), textInset))
		})
	}
}

func renderWithChildren(t *testing.T, c templ.Component, children string) string {
	t.Helper()
	var buf bytes.Buffer
	ctx := templ.WithChildren(context.Background(), child(children))
	require.New(t).NoError(c.Render(ctx, &buf))
	return buf.String()
}

func classOf(markup string) string {
	start := strings.Index(markup, `class="`)
	if start < 0 {
		return ""
	}
	rest := markup[start+len(`class="`):]
	return html.UnescapeString(rest[:strings.Index(rest, `"`)])
}
