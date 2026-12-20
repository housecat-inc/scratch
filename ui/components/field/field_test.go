package field

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/checkbox"
	"github.com/housecat-inc/scratch/ui/components/combobox"
	"github.com/housecat-inc/scratch/ui/components/input"
	"github.com/housecat-inc/scratch/ui/components/selectbox"
	"github.com/housecat-inc/scratch/ui/components/textarea"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(context.Background(), &buf))
	return buf.String()
}

// in renders control as the children of a field.
func in(field templ.Component, control templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return field.Render(templ.WithChildren(ctx, control), w)
	})
}

func TestField(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "the label points at the control, which takes the field's id",
			in:       in(Field(Props{ID: "name", Label: "Name"}), input.Input(input.Props{Name: "name"})),
			contains: []string{`<label id="name-label" for="name" data-slot="field-label" class="type-body-200-medium text-foreground">Name</label>`, `<input id="name" type="text" name="name"`},
			notIn:    []string{`aria-describedby`, `aria-invalid="`, ` required`},
		},
		{
			_name:    "help and error describe the control, and the error marks it invalid",
			in:       in(Field(Props{Error: "Enter a name.", Help: "Shown to recipients.", ID: "name", Label: "Name"}), input.Input(input.Props{})),
			contains: []string{`aria-describedby="name-help name-error"`, `aria-invalid="true"`, `<p id="name-help" data-slot="field-help" class="type-caption-100 text-muted-foreground">Shown to recipients.</p>`, `<p id="name-error" data-slot="field-error" class="type-caption-100 text-destructive">Enter a name.</p>`},
		},
		{
			_name:    "a required field requires its control",
			in:       in(Field(Props{ID: "q", Required: true}), textarea.Textarea(textarea.Props{Name: "q"})),
			contains: []string{`<textarea id="q" name="q" rows="4" required`},
		},
		{
			_name:    "a select's trigger takes the field's id, and its list the field's label",
			in:       in(Field(Props{ID: "x", Label: "X"}), selectbox.Select(selectbox.SelectProps{Items: []selectbox.Entry{{Label: "A", Value: "a"}}})),
			contains: []string{`<label id="x-label" for="x"`, `<button type="button" id="x" role="combobox"`, `aria-labelledby="x-label"`, `role="listbox" aria-labelledby="x-label"`, `popovertarget="x-select-positioner"`},
			notIn:    []string{`aria-label=""`},
		},
		{
			_name:    "a second select in a field is on its own: its own id, named by its own label, not required by the field",
			in:       in(Field(Props{ID: "every", Label: "Every", Required: true}), templ.Join(input.Input(input.Props{Name: "n"}), selectbox.Select(selectbox.SelectProps{Items: []selectbox.Entry{{Label: "days", Value: "d"}}, Label: "Unit", Name: "unit"}))),
			contains: []string{`<input id="every" type="text" name="n" required`, `aria-label="Unit"`, `role="listbox" aria-label="Unit"`, `<input type="hidden" name="unit" value="d"`},
			notIn:    []string{`every-select`, `name="unit" value="d" required`},
		},
		{
			_name:    "a control's own id wins, and the label follows it",
			in:       in(Field(Props{ID: "a", Label: "Name"}), input.Input(input.Props{ID: "b"})),
			contains: []string{`<label id="a-label" for="b"`, `<input id="b"`},
		},
		{
			_name:    "only the first control takes the field",
			in:       in(Field(Props{Error: "Too often.", ID: "every", Label: "Every"}), templ.Join(input.Input(input.Props{Name: "n"}), selectbox.Select(selectbox.SelectProps{Name: "unit", Items: []selectbox.Entry{{Label: "days", Value: "d"}}}))),
			contains: []string{`<input id="every" type="text" name="n" aria-describedby="every-error" aria-invalid="true"`, `<input type="hidden" name="unit" value="d"`, `<button type="button" role="combobox"`},
		},
		{
			_name:    "an inline field is its whole labelled row: the checkbox, then its label and help",
			in:       in(Inline(Props{Help: "Adds a line under your messages.", ID: "footer", Label: "Add a footer"}), checkbox.Checkbox(checkbox.Props{Checked: true, Name: "footer"})),
			contains: []string{`<label data-slot="field" data-layout="inline"`, `<input type="checkbox" id="footer" name="footer" checked aria-describedby="footer-help"`, `<span data-slot="field-label" class="type-body-200 text-foreground">Add a footer</span>`, `<span id="footer-help" data-slot="field-help"`},
			notIn:    []string{`for=`},
		},
		{
			_name:    "an inline field's error marks its checkbox invalid, and its required state requires it",
			in:       in(Inline(Props{Error: "Accept to go on.", ID: "terms", Label: "I accept", Required: true}), checkbox.Checkbox(checkbox.Props{Name: "terms"})),
			contains: []string{`required aria-describedby="terms-error" aria-invalid="true"`, `<span id="terms-error" data-slot="field-error"`},
		},
		{
			_name:    "a row sets fields two abreast",
			in:       Row(),
			contains: []string{`data-slot="field-row"`, `sm:grid-cols-2`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := render(t, tt.in)
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
}

// TestFieldWiresTriggers covers selectbox and combobox field triggers in a
// Field: each wears an id the label points at, takes its name from the label
// rather than the Root's, and is described and marked invalid by the Field.
func TestFieldWiresTriggers(t *testing.T) {
	items := []selectbox.Entry{{Label: "Daily", Value: "d"}}
	sb := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return selectbox.Root(selectbox.RootProps{ID: "s", Items: items, Label: "Repeat", Value: "d"}).Render(templ.WithChildren(ctx, selectbox.Trigger(selectbox.TriggerProps{})), w)
	})
	cb := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return combobox.Root(combobox.RootProps{ID: "c", Items: []combobox.Entry{{Label: "Receipts", Value: "r"}}, Label: "Label"}).Render(templ.WithChildren(ctx, combobox.TriggerField(combobox.TriggerFieldProps{})), w)
	})
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a selectbox trigger wears the field's id and is named by its label",
			in:       in(Field(Props{Error: "Pick one.", ID: "repeat", Label: "Repeat", Required: true}), sb),
			contains: []string{`<label id="repeat-label" for="repeat"`, `<button type="button" id="repeat" role="combobox"`, `aria-labelledby="repeat-label"`, `aria-required="true"`, `aria-describedby="repeat-error"`, `aria-invalid="true"`},
			notIn:    []string{`aria-label="Repeat"`},
		},
		{
			_name:    "a combobox trigger keeps its own id, which the label follows",
			in:       in(Field(Props{ID: "label", Label: "Label"}), cb),
			contains: []string{`<label id="label-label" for="c-trigger"`, `id="c-trigger"`, `aria-labelledby="label-label"`},
			notIn:    []string{`aria-label="Label"`},
		},
		{
			_name:    "outside a field a trigger is named by its root",
			in:       sb,
			contains: []string{`aria-label="Repeat"`},
			notIn:    []string{`aria-labelledby`, `id="repeat"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := render(t, tt.in)
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
}
