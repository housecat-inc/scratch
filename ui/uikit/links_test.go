package uikit

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinkedText(t *testing.T) {
	tests := []struct{ _name, in, out string }{
		{"literal markup", "<b>hello</b> **world**\nnext", "&lt;b&gt;hello&lt;/b&gt; **world**\nnext"},
		{"query", "https://example.org/?a=1&b=2", `<a href="https://example.org/?a=1&amp;b=2">https://example.org/?a=1&amp;b=2</a>`},
		{"punctuation", "See (https://example.org/a_(b)).", `See (<a href="https://example.org/a_(b)">https://example.org/a_(b)</a>).`},
		{"www", "www.example.org", `<a href="https://www.example.org">www.example.org</a>`},
		{"unsafe", "javascript:alert(1)", "javascript:alert(1)"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, LinkedText(tt.in, nil).Render(t.Context(), &out))
			assert.Equal(t, tt.out, out.String())
		})
	}
}

func TestMarkdownLinkAttributes(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, MarkdownWithLinks(`[safe](/mail/t1) [unsafe](javascript:alert(1)) <a href="/mail" hx-get="/delete">raw</a>`, func(href string) map[string]string {
		return map[string]string{"href": href + "?chat=one", "hx-get": href + "?_partial=1&chat=one"}
	}).Render(t.Context(), &out))
	assert.Contains(t, out.String(), `href="/mail/t1?chat=one"`)
	assert.Contains(t, out.String(), `hx-get="/mail/t1?_partial=1&amp;chat=one"`)
	assert.NotContains(t, out.String(), "javascript:")
	assert.NotContains(t, out.String(), "/delete")
}
