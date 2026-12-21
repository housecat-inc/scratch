package codex

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusDot(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "active pulses teal and reads as working",
			in:       StatusDot("active"),
			contains: []string{"bg-teal-600", "motion-safe:animate-pulse", "size-2", `role="img"`, `aria-label="Working"`, `title="Working"`},
			notIn:    []string{"aria-hidden", "hidden"},
		},
		{
			_name:    "waiting is amber and reads as needing input",
			in:       StatusDot("waiting"),
			contains: []string{"bg-amber-500", `role="img"`, `aria-label="Needs input"`, `title="Needs input"`},
			notIn:    []string{"animate-pulse"},
		},
		{
			_name:    "a system error is destructive and reads as an error",
			in:       StatusDot("systemError"),
			contains: []string{"bg-destructive", `role="img"`, `aria-label="Error"`, `title="Error"`},
			notIn:    []string{"animate-pulse"},
		},
		{
			_name: "idle draws nothing",
			in:    StatusDot("idle"),
			notIn: []string{"<span"},
		},
		{
			_name: "an unknown status draws nothing",
			in:    StatusDot(""),
			notIn: []string{"<span"},
		},
		{
			_name:    "a mark beside text is hidden from screen readers",
			in:       StatusDotMark("active"),
			contains: []string{"bg-teal-600", `aria-hidden="true"`},
			notIn:    []string{`role="img"`, "aria-label"},
		},
		{
			_name: "live dots render every status and show only the current one",
			in:    LiveStatusDots(LiveStatusDotsIn{Status: "waiting"}),
			contains: []string{
				`aria-label="Working" title="Working" hidden hx-live:hidden="data.threadStatus !== &#39;active&#39;"`,
				`aria-label="Needs input" title="Needs input" hx-live:hidden="data.threadStatus !== &#39;waiting&#39;"`,
				`aria-label="Error" title="Error" hidden hx-live:hidden="data.threadStatus !== &#39;systemError&#39;"`,
			},
			notIn: []string{"ring-"},
		},
		{
			_name:    "reverse working dot is ringed in the background colour",
			in:       LiveStatusDots(LiveStatusDotsIn{Reverse: true, Status: "active"}),
			contains: []string{"bg-teal-600", "ring-2", "ring-background", `aria-label="Working" title="Working" hx-live:hidden`},
		},
		{
			_name:    "reverse needs-input dot is ringed in the background colour",
			in:       LiveStatusDots(LiveStatusDotsIn{Reverse: true, Status: "waiting"}),
			contains: []string{"bg-amber-500", "ring-2", "ring-background", `aria-label="Needs input" title="Needs input" hx-live:hidden`},
		},
		{
			_name:    "reverse error dot is ringed in the background colour",
			in:       LiveStatusDots(LiveStatusDotsIn{Reverse: true, Status: "systemError"}),
			contains: []string{"bg-destructive", "ring-2", "ring-background", `aria-label="Error" title="Error" hx-live:hidden`},
		},
		{
			_name:    "reverse idle renders every dot hidden",
			in:       LiveStatusDots(LiveStatusDotsIn{Reverse: true, Status: "idle"}),
			contains: []string{`aria-label="Working" title="Working" hidden`, `aria-label="Needs input" title="Needs input" hidden`, `aria-label="Error" title="Error" hidden`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(tt.in.Render(context.Background(), &buf))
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
