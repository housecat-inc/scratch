package star

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/button"
)

func TestStar(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "unstarred renders a typed toggle with its state as attributes",
			in:    Props{},
			contains: []string{
				`type="button"`,
				`data-slot="star"`,
				`aria-label="Star"`,
				`aria-pressed="false"`,
				`d="` + Glyph + `"`,
			},
			notIn: []string{`aria-busy=`, ` disabled data-slot`, `class="gm-star`},
		},
		{
			_name:    "starred sets aria-pressed and adds no class",
			in:       Props{Starred: true},
			contains: []string{`aria-pressed="true"`},
			notIn:    []string{`aria-busy=`, ` on"`},
		},
		{
			_name:    "pending renders aria-busy and not disabled",
			in:       Props{Pending: true, Starred: true},
			contains: []string{`aria-busy="true"`, `aria-pressed="true"`},
			notIn:    []string{` disabled data-slot`},
		},
		{
			_name:    "disabled renders the disabled attribute",
			in:       Props{Disabled: true},
			contains: []string{` disabled data-slot="star"`},
		},
		{
			_name: "the outline paints over the fill with round points",
			in:    Props{},
			notIn: []string{"paint-order"},
			contains: []string{
				"[&amp;_path]:[stroke-linecap:round]",
				"[&amp;_path]:[stroke-linejoin:round]",
				"[&amp;_path]:stroke-transparent",
				"[&amp;_path]:stroke-[1.5px]",
			},
		},
		{
			_name: "hover and focus-visible outline an unpressed star in the star colour",
			in:    Props{},
			contains: []string{
				"hover:[&amp;_path]:stroke-[color:var(--star-color,var(--color-star))]",
				"focus-visible:[&amp;_path]:stroke-[color:var(--star-color,var(--color-star))]",
			},
			notIn: []string{" hover:[&amp;_path]:stroke-foreground", " focus-visible:[&amp;_path]:stroke-foreground"},
		},
		{
			_name: "hover and focus-visible outline a pressed star in the foreground",
			in:    Props{Starred: true},
			contains: []string{
				"aria-pressed:hover:[&amp;_path]:stroke-foreground",
				"aria-pressed:focus-visible:[&amp;_path]:stroke-foreground",
			},
		},
		{
			_name: "state colours key off aria-pressed and aria-busy",
			in:    Props{},
			contains: []string{
				"text-[color:var(--star-color,var(--color-border))]",
				"aria-pressed:text-[color:var(--star-color,var(--color-star))]",
				"aria-busy:aria-pressed:text-[color:var(--star-color,var(--color-star))]/50",
				"aria-busy:[&amp;_path]:stroke-[color:var(--star-color,var(--color-star))]",
			},
		},
		{
			_name: "pending keeps the hover colours and the outline width",
			in:    Props{Pending: true, Starred: true},
			notIn: []string{
				"aria-busy:hover:",
				"aria-busy:focus-visible:",
				"aria-busy:[&amp;_path]:stroke-[1",
				"aria-busy:[&amp;_path]:stroke-[2",
				"aria-busy:[&amp;_path]:stroke-[3",
			},
		},
		{
			_name: "pending draws nothing behind the glyph",
			in:    Props{Pending: true},
			notIn: []string{"before:", "--star-disc", "animate-pulse", "[&amp;_svg]:relative"},
		},
		{
			_name:    "caller class merges last",
			in:       Props{Class: "-ms-1.5 size-10"},
			contains: []string{"-ms-1.5", "size-10"},
			notIn:    []string{"size-8"},
		},
		{
			_name:    "caller attributes merge over the defaults",
			in:       Props{Attributes: templ.Attributes{"aria-label": "Unstar", "hx-post": "/star"}},
			contains: []string{`aria-label="Unstar"`, `hx-post="/star"`},
			notIn:    []string{`aria-label="Star"`},
		},
		{
			_name:    "type passes through for a form submit",
			in:       Props{Type: button.TypeSubmit},
			contains: []string{`type="submit"`},
		},
		{
			_name:    "tooltip wraps the star",
			in:       Props{Tooltip: "Star"},
			contains: []string{`data-slot="tooltip-trigger"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Star(tt.in).Render(context.Background(), &buf))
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
