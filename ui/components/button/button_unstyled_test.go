package button

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnstyled(t *testing.T) {
	tests := []struct {
		_name    string
		in       ButtonUnstyledProps
		contains []string
		notIn    []string
		slot     string
	}{
		{
			_name:    "empty props render a bare button",
			in:       ButtonUnstyledProps{},
			contains: []string{"<button", `type="button"`, "</button>"},
			notIn:    []string{"class=", "id=", "data-slot", "disabled", "form="},
		},
		{
			_name:    "href renders an anchor",
			in:       ButtonUnstyledProps{Href: "/tasks", Target: "_blank"},
			contains: []string{"<a", `href="/tasks"`, `target="_blank"`},
			notIn:    []string{"<button", "type="},
		},
		{
			_name:    "a disabled link stays a button so it cannot be followed",
			in:       ButtonUnstyledProps{Disabled: true, Href: "/tasks"},
			contains: []string{"<button", "disabled"},
			notIn:    []string{"<a ", "href="},
		},
		{
			_name:    "submit type is emitted verbatim",
			in:       ButtonUnstyledProps{Type: TypeSubmit},
			contains: []string{`type="submit"`},
		},
		{
			_name:    "form associates the button with a form elsewhere in the page",
			in:       ButtonUnstyledProps{Form: "settings"},
			contains: []string{`form="settings"`},
		},
		{
			_name:    "slot names the component that rendered the element",
			in:       ButtonUnstyledProps{ID: "send", Slot: "icon-button"},
			contains: []string{`id="send"`, `data-slot="icon-button"`},
		},
		{
			_name: "a data-slot in attributes replaces the slot instead of duplicating it",
			in:    ButtonUnstyledProps{Slot: "button-icon", Attributes: templ.Attributes{"data-slot": "x"}},
			slot:  "x",
		},
		{
			_name: "attributes pass through and booleans toggle bare attributes",
			in: ButtonUnstyledProps{Attributes: templ.Attributes{
				"data-off":  false,
				"data-open": true,
				"hx-post":   "/tasks/1/done",
			}},
			contains: []string{`hx-post="/tasks/1/done"`, "data-open"},
			notIn:    []string{"data-off"},
		},
		{
			_name:    "class is written verbatim so legacy css names survive",
			in:       ButtonUnstyledProps{Class: "gm-icon-btn danger"},
			contains: []string{`class="gm-icon-btn danger"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			r.NoError(ButtonUnstyled(tt.in).Render(context.Background(), &buf))

			out := buf.String()
			if tt.slot != "" {
				slots := regexp.MustCompile(`data-slot="([^"]*)"`).FindAllStringSubmatch(out, -1)
				r.Len(slots, 1)
				a.Equal(tt.slot, slots[0][1])
			}
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, want := range tt.notIn {
				a.NotContains(out, want)
			}
		})
	}
}
