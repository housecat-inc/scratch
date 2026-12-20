package uikit

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReaderHeadKeepsRoomForTheSubject pins the subject's floor at every
// width: its track never goes below --reader-subject-min, and the toolbar
// can shrink, on one line, so what shrinks is what in it can.
func TestReaderHeadKeepsRoomForTheSubject(t *testing.T) {
	r := require.New(t)
	var body strings.Builder
	err := ReaderHead("").Render(templ.WithChildren(context.Background(), ReaderToolbar("")), &body)
	r.NoError(err)

	html := body.String()
	a := assert.New(t)
	a.Contains(html, "grid-cols-[var(--reader-gutter)_minmax(var(--reader-subject-min),1fr)_auto]")
	a.Contains(html, "min-w-0")
	a.Contains(html, "flex-nowrap")
	a.NotContains(html, "max-sm:")
}

// TestReaderToolbarUsesSharedToolbar pins the reader's actions onto the shared
// component, so its run of icon buttons is one stop in the tab sequence rather
// than one per action. The classes that place it -- the auto margin, and
// min-w-0 on one line, which lets the head shrink it rather than the subject
// -- arrive through Class.
func TestReaderToolbarUsesSharedToolbar(t *testing.T) {
	r := require.New(t)
	var body strings.Builder
	err := ReaderToolbar("").Render(context.Background(), &body)
	r.NoError(err)

	html := body.String()
	a := assert.New(t)
	a.Contains(html, `data-toolbar`)
	a.Contains(html, `data-slot="gm-reader-toolbar"`)
	// One slot, so the selector in mailthread.templ still finds this element.
	a.Equal(1, strings.Count(html, "data-slot="))
	a.Contains(html, `aria-label="Actions"`)
	a.Contains(html, "ml-auto")
	a.Contains(html, "min-w-0")
	a.Contains(html, "flex-nowrap")
	// Left to the script, which is the only thing that can count the actions
	// this toolbar conditionally renders.
	a.NotContains(html, `role="toolbar"`)
}
