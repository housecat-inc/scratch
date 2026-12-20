package radio

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(context.Background(), &buf))
	return buf.String()
}

func TestRadio(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a radio is the native input drawn as the kit's round box, with a dot that shows when picked",
			in:       Radio(Props{Checked: true, Name: "icon-choice-p", Value: ""}),
			contains: []string{`<span data-slot="radio"`, `<input type="radio" name="icon-choice-p" value="" checked data-slot="radio-control"`, `appearance-none`, `checked:bg-primary`, `peer-checked:opacity-100`},
			notIn:    []string{`sr-only`},
		},
		{
			_name:    "a bare radio is the input alone, hidden visually and named by its label",
			in:       Radio(Props{Attributes: templ.Attributes{"hx-post": "/pick"}, Bare: true, Form: "none", Label: "mail", Name: "icon-choice-p", Value: "lucide:mail"}),
			contains: []string{`<input type="radio" name="icon-choice-p" value="lucide:mail" form="none" aria-label="mail" data-slot="radio-control" class="sr-only" hx-post="/pick"`},
			notIn:    []string{`data-slot="radio"`, `checked`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := render(t, tt.in)
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, bad := range tt.notIn {
				assert.NotContains(t, got, bad)
			}
		})
	}
}
