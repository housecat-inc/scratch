package checkbox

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

func TestCheckbox(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a checkbox is the native input drawn as the kit's box, with a check that shows when ticked",
			in:       Checkbox(Props{Checked: true, Name: "footer"}),
			contains: []string{`<span data-slot="checkbox"`, `<input type="checkbox" name="footer" checked data-slot="checkbox-control"`, `appearance-none`, `checked:bg-primary`, `peer-checked:opacity-100`, `peer-indeterminate:opacity-100`},
			notIn:    []string{`id=`},
		},
		{
			_name:    "a checkbox posts its value, and takes its own id",
			in:       Checkbox(Props{ID: "preferred", Name: "preferred", Value: "true"}),
			contains: []string{`id="preferred" name="preferred" value="true"`},
			notIn:    []string{`value="true" checked`},
		},
		{
			_name:    "an icon replaces the check",
			in:       Checkbox(Props{Icon: templ.Raw(`<svg data-test-icon></svg>`)}),
			contains: []string{`data-test-icon`},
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
