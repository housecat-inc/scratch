package copychip

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyChip(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "copies its value from a tooltipped button",
			in:    Props{Tooltip: "Copy email", Value: "noah@example.com"},
			contains: []string{
				`data-slot="tooltip"`,
				`role="tooltip"`,
				`>Copy email</span>`,
				`<button type="button"`,
				`data-slot="copy-chip"`,
				`data-copy-value="noah@example.com"`,
				`aria-label="Copy email noah@example.com"`,
				`data-slot="copy-chip-value">noah@example.com</span>`,
				`data-slot="copy-chip-glyph"`,
				`data-slot="copy-chip-copied"`,
				`data-client-action="copy"`,
			},
			notIn: []string{`title="`},
		},
		{
			_name: "falls back to a plain copy label",
			in:    Props{Value: "4d2f"},
			contains: []string{
				`>Copy</span>`,
				`aria-label="Copy 4d2f"`,
			},
		},
		{
			_name: "passes class and attributes to the button",
			in:    Props{Attributes: templ.Attributes{"data-x": "1"}, Class: "shrink-0", Value: "v"},
			contains: []string{
				`data-x="1"`,
				`shrink-0`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(CopyChip(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}
