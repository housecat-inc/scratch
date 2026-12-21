package layouts

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/css"
)

func TestViewportStub(t *testing.T) {
	a := assert.New(t)
	var buf bytes.Buffer
	require.NoError(t, ViewportStub().Render(context.Background(), &buf))
	out := buf.String()

	a.Equal("(width >= 48rem)", DockedQuery)
	a.Equal("(width < 48rem)", CompactQuery)
	a.Equal("(48rem <= width < calc(16rem + 35rem))", NarrowQuery)
	a.Equal("(48rem <= width < calc(16rem + 400px + 35rem))", NarrowWithRailQuery)
	a.Contains(out, `data-docked="(width &gt;= 48rem)"`)
	a.Contains(out, `data-compact="(width &lt; 48rem)"`)
	a.Contains(out, `data-narrow="(48rem &lt;= width &lt; calc(16rem + 35rem))"`)
	a.Contains(out, `data-narrow-with-rail="(48rem &lt;= width &lt; calc(16rem + 400px + 35rem))"`)
	a.Contains(out, "viewport.narrow = data.narrow;")
	a.Contains(out, "viewport.narrowWithRail = data.narrowWithRail;")
	a.Contains(out, "window.HousecatViewport")
}

// TestViewportFallback pins the copies the rest of the shell keeps of these
// queries to the Go constants. ui/dom/viewport.ts builds window.HousecatViewport
// itself on a page without ViewportStub, such as a Storybook story or a
// component test, from literals of its own; and the docked width is
// --breakpoint-docked in the theme, which a media query cannot read.
func TestViewportFallback(t *testing.T) {
	a := assert.New(t)
	ts, err := os.ReadFile(filepath.Join("..", "dom", "viewport.ts"))
	require.NoError(t, err)

	for name, query := range map[string]string{
		"compact":        CompactQuery,
		"docked":         DockedQuery,
		"narrow":         NarrowQuery,
		"narrowWithRail": NarrowWithRailQuery,
	} {
		want := name + `: "` + query + `"`
		a.Truef(strings.Contains(string(ts), want), "ui/dom/viewport.ts does not fall back to %s", want)
	}
	a.Contains(css.Theme, "--breakpoint-docked: "+dockedWidth+";")
}
