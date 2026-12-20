package uikit

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarkdown(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		out   string
	}{
		{_name: "safe link", in: "[Housecat](https://housecat.com)", out: `<p><a href="https://housecat.com" rel="nofollow noreferrer">Housecat</a></p>` + "\n"},
		{_name: "unsafe link", in: `[bad](javascript:alert(1))`, out: "<p>bad</p>\n"},
		{_name: "raw html", in: `<script>alert(1)</script>`, out: "\n"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var out bytes.Buffer
			r.NoError(Markdown(tt.in).Render(t.Context(), &out))
			a.Equal(tt.out, out.String())
		})
	}
}
