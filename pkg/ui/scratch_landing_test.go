package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScratchLanding(t *testing.T) {
	tests := []struct {
		count int
		name  string
		want  string
	}{
		{name: "loads the landing script", count: 1, want: `/assets/landing.js?v=`},
		{name: "never loads the app's script bundle", count: 0, want: `/assets/ui.js`},
		{name: "opts the document out of the app shell's pinned body", count: 1, want: `<html lang="en" class="landing scroll-smooth">`},
		{name: "draws the hero on the mint drift", count: 1, want: `class="absolute inset-0 -z-10 landing-mint"`},
		{name: "shows three steps each with an animated visual", count: 3, want: `data-slot="landing-visual"`},
		{name: "offers the install command to copy", count: 1, want: scratchInstall},
		{name: "links to the repository", count: 4, want: `href="` + scratchGitHub + `"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			r.NoError(ScratchLanding().Render(t.Context(), &buf))
			a.Equal(tt.count, strings.Count(buf.String(), tt.want))
		})
	}
}
