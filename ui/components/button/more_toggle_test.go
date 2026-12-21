package button

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMoreToggle(t *testing.T) {
	tests := []struct {
		_name    string
		in       MoreToggleProps
		contains []string
		notIn    []string
	}{
		{
			_name: "renders a typed toggle button with the ring and no responsive class",
			in:    MoreToggleProps{},
			contains: []string{
				`type="button"`,
				`data-sidebar-toggle`,
				`data-slot="more-toggle"`,
				"focus-visible:ring-2",
				"text-muted-foreground",
				">More projects (3)<",
			},
			notIn: []string{"lg:hidden"},
		},
		{
			_name:    "caller class merges in",
			in:       MoreToggleProps{Class: "lg:hidden"},
			contains: []string{"lg:hidden", "focus-visible:ring-ring"},
		},
		{
			_name:    "caller attributes merge with the toggle marker",
			in:       MoreToggleProps{Attributes: templ.Attributes{"aria-expanded": "false"}},
			contains: []string{`aria-expanded="false"`, "data-sidebar-toggle"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			label := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, "More projects (3)")
				return err
			})
			var buf bytes.Buffer
			r.NoError(MoreToggle(tt.in).Render(templ.WithChildren(context.Background(), label), &buf))
			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}
