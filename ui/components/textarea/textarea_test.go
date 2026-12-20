package textarea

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

func TestTextarea(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a textarea is four lines in the input's box",
			in:       Textarea(Props{Name: "q"}),
			contains: []string{`<textarea name="q" rows="4"`, `data-slot="textarea"`, `border-input`, `type-body-300`, "\n</textarea>"},
			notIn:    []string{`field-sizing-content`},
		},
		{
			_name:    "MaxLength caps the value",
			in:       Textarea(Props{MaxLength: 5000}),
			contains: []string{`maxlength="5000"`},
		},
		{
			_name:    "a textarea's value follows a newline the parser drops, so a leading blank line survives",
			in:       Textarea(Props{Value: "\nSig"}),
			contains: []string{"\n\nSig</textarea>"},
		},
		{
			_name:    "a mono textarea is in the code face, and AutoResize grows it with its text",
			in:       Textarea(Props{AutoResize: true, Mono: true, Rows: 16}),
			contains: []string{`rows="16"`, `type-code-300`, `md:type-code-200`, `field-sizing-content`},
			notIn:    []string{`type-body-300`},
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
