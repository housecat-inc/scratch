package chatsuggestions

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, props Props) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, Prompts(props).Render(context.Background(), &buf))
	return buf.String()
}

func TestPrompts(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name:    "the root names itself so a script or test can scope to it",
			in:       Props{Heading: "What next?", Prompts: []string{"One"}},
			contains: []string{`data-slot="chat-suggestions"`, "What next?", `role="group"`, `aria-label="Suggested prompts"`},
		},
		{
			_name:    "each prompt states what it would write, and says it once as a label",
			in:       Props{Prompts: []string{"Summarize my inbox", "What could I archive?"}},
			contains: []string{`data-prompt="Summarize my inbox"`, `data-prompt="What could I archive?"`, ">Summarize my inbox<", ">What could I archive?<"},
		},
		{
			_name: "a chip is the standard outline button, so it reads as something to press",
			in:    Props{Prompts: []string{"One"}},
			contains: []string{
				`data-slot="button"`,
				`data-variant="outline"`,
				`data-size="sm"`,
				"cursor-pointer",
				"button-variant-outline",
				"shadow-(--button-shadow)",
			},
		},
		{
			_name:    "a prompt is a sentence, so a chip wraps rather than running past the rail's edge",
			in:       Props{Prompts: []string{"One"}},
			contains: []string{"whitespace-normal", "max-w-full", "button-size-sm", "min-h-[var(--button-h)]"},
			notIn:    []string{"whitespace-nowrap"},
		},
		{
			_name: "a chip carries no glyph, so its width is its label and nothing else",
			in:    Props{Prompts: []string{"One"}},
			notIn: []string{"button-glyph", "<svg"},
		},
		{
			_name:    "the caller's classes reach the root, which is how the chat hides the block",
			in:       Props{Class: "group-has-[[data-outgoing]]/chat:hidden", Prompts: []string{"One"}},
			contains: []string{"group-has-[[data-outgoing]]/chat:hidden"},
		},
		{
			_name: "no prompts renders no chips",
			in:    Props{Heading: "What next?"},
			notIn: []string{"data-prompt=", `data-slot="button"`},
		},
		{
			_name:    "attributes land on the root, where a tour anchors to the prompts",
			in:       Props{Attributes: templ.Attributes{"data-tour-anchor": "chat-prompts"}, Prompts: []string{"One"}},
			contains: []string{`data-slot="chat-suggestions" data-tour-anchor="chat-prompts"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, tt.in)
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, want := range tt.notIn {
				a.NotContains(out, want)
			}
		})
	}
}

// A chip carries no click handler of its own: the composer owns the field and
// so owns the filling. A handler appearing here means that contract moved.
func TestPromptsShipNoScript(t *testing.T) {
	out := render(t, Props{Heading: "What next?", Prompts: []string{"One", "Two"}})
	assert.NotContains(t, out, "hx-on:")
	assert.NotContains(t, out, "<script")
	assert.Equal(t, 2, strings.Count(out, "data-prompt="))
}
