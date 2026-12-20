package segmented

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, p Props) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, Segmented(p).Render(context.Background(), &buf))
	return buf.String()
}

func TestSegmented(t *testing.T) {
	out := render(t, Props{Label: "Area", Items: []Item{
		{Href: "/mail", Icon: icons.Mail, Label: "Mail"},
		{Active: true, Href: "/mail?chat=new", Icon: icons.Chat, Label: "Chat"},
	}})
	a := assert.New(t)
	a.Contains(out, `role="tablist"`)
	a.Contains(out, `aria-label="Area"`)
	a.Contains(out, `data-slot="segmented"`)
	a.Contains(out, `--segmented-index:1;--segmented-count:2`)
	a.Contains(out, `data-slot="segmented-thumb"`)
	a.Equal(2, strings.Count(out, `role="tab"`))
	a.Contains(out, `href="/mail?chat=new" aria-selected="true" tabindex="0"`)
	a.Contains(out, `href="/mail" aria-selected="false" tabindex="-1"`)
	a.Equal(1, strings.Count(out, `data-active data-slot="segmented-item"`))
}

func TestSegmentedNoneActive(t *testing.T) {
	out := render(t, Props{Label: "Area", Items: []Item{
		{Href: "/mail", Icon: icons.Mail, Label: "Mail"},
		{Href: "/mail?chat=new", Icon: icons.Chat, Label: "Chat"},
	}})
	a := assert.New(t)
	a.Contains(out, `--segmented-index:0;--segmented-count:2`)
	a.Contains(out, `data-none-active data-slot="segmented"`)
	a.Contains(out, `href="/mail" aria-selected="false" tabindex="0"`)
	a.Contains(out, `href="/mail?chat=new" aria-selected="false" tabindex="-1"`)
	a.NotContains(out, `aria-selected="true"`)
	a.NotContains(out, `data-active data-slot="segmented-item"`)
}

func TestSegmentedActiveHasNoNoneActive(t *testing.T) {
	out := render(t, Props{Label: "Area", Items: []Item{
		{Active: true, Href: "/mail", Icon: icons.Mail, Label: "Mail"},
		{Href: "/mail?chat=new", Icon: icons.Chat, Label: "Chat"},
	}})
	assert.NotContains(t, out, `data-none-active`)
}

func TestSegmentedThumbHidesWhenNoneActive(t *testing.T) {
	out := render(t, Props{Label: "Area", Items: []Item{{Href: "/mail", Label: "Mail"}}})
	root := classTokens(t, out, "segmented")
	thumb := classTokens(t, out, "segmented-thumb")
	assert.Contains(t, root, "group/segmented")
	assert.Contains(t, thumb, "group-data-[none-active]/segmented:hidden")
}

// TestSegmentedTouchFloor grows the track below docked so
// each item, inset by the track's default 2px padding, is 44px tall: the least a fingertip
// lands on reliably. The thumb shares the items' inset and follows.
func TestSegmentedTouchFloor(t *testing.T) {
	out := render(t, Props{Label: "Area", Items: []Item{{Href: "/mail", Label: "Mail"}, {Href: "/mail?chat=new", Label: "Chat"}}})
	a := assert.New(t)
	root := classTokens(t, out, "segmented")
	a.Contains(root, "h-9")
	a.Contains(root, "max-docked:h-12")
	a.NotContains(root, "touch:h-12")
	a.Contains(root, "[--segmented-inset:2px]")
	a.Contains(root, "p-(--segmented-inset)")
	a.Contains(classTokens(t, out, "segmented-thumb"), "inset-y-(--segmented-inset)")
}

// classTokens returns the class tokens of the element with the given
// data-slot; TwMerge's output order is not stable, so tests compare tokens.
func classTokens(t *testing.T, html, slot string) []string {
	t.Helper()
	tag := regexp.MustCompile(`(?s)<[a-z]+[^<>]*data-slot="` + regexp.QuoteMeta(slot) + `"[^<>]*>`).FindString(html)
	require.NotEmpty(t, tag, "no data-slot=%q in %s", slot, html)
	m := regexp.MustCompile(`class="([^"]*)"`).FindStringSubmatch(tag)
	require.NotNil(t, m, "no class on data-slot=%q: %s", slot, tag)
	return strings.Fields(m[1])
}

func TestSegmentedBadgeRendersInsideItem(t *testing.T) {
	badge := templ.Raw(`<span data-badge></span>`)
	out := render(t, Props{Label: "Area", Items: []Item{
		{Active: true, Badge: badge, Href: "/mail", Icon: icons.Mail, Label: "Mail"},
	}})
	a := assert.New(t)
	a.Contains(out, `<span data-badge></span>`)
	a.Contains(out, `>Mail</span>`)
	a.Regexp(regexp.MustCompile(`data-slot="segmented-label" class="[^"]*">Mail</span>\s*<span data-badge></span>`), out)
}
