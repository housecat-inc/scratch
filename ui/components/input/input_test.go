package input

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

func TestInput(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a plain input is a text box in the body face at every width, with no id outside a field",
			in:       Input(Props{Name: "q"}),
			contains: []string{`<input type="text" name="q"`, `data-slot="input"`, `border-input`, `squircle-lg`, `type-body-300`, `md:type-body-200`},
			notIn:    []string{`id=`, `type-code`, `aria-invalid="`},
		},
		{
			_name:    "a mono input sets its value in the code face at every width",
			in:       Input(Props{Mono: true, Name: "q"}),
			contains: []string{`type-code-300`, `md:type-code-200`},
			notIn:    []string{`type-body-300`, `md:type-body-200`},
		},
		{
			_name:    "a read-only input is tinted",
			in:       Input(Props{Readonly: true, Value: "ABCD-1234"}),
			contains: []string{`readonly`, `bg-muted`, `value="ABCD-1234"`},
		},
		{
			_name:    "a typed input names its type, and a file input its accept list",
			in:       templ.Join(Input(Props{Type: TypeEmail}), Input(Props{FileAccept: "image/*", Type: TypeFile})),
			contains: []string{`type="email"`, `type="file" accept="image/*"`, `file:me-3`},
		},
		{
			_name:    "MaxLength caps the value",
			in:       Input(Props{MaxLength: 200}),
			contains: []string{`maxlength="200"`},
		},
		{
			_name:    "HasError marks a standalone input invalid",
			in:       Input(Props{HasError: true}),
			contains: []string{`aria-invalid="true"`},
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
