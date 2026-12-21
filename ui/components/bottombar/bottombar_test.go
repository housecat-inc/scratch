package bottombar

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/button"
	"github.com/housecat-inc/scratch/ui/icons"
)

func render(t *testing.T, ctx context.Context, p Props) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, BottomBar(p).Render(ctx, &buf))
	return buf.String()
}

// classTokensFor extracts the space-separated class tokens of the element
// carrying the given data-slot value, matching the tag regardless of
// attribute order. Use this instead of an exact-string or substring
// assertion against a TwMerge'd class attribute: the vendored
// tailwind-merge-go builds its output by joining from a Go map, so a merged
// string's token ORDER is not guaranteed stable across process runs, even
// though the token set is.
func classTokensFor(t *testing.T, html, dataSlot string) []string {
	t.Helper()
	tagRe := regexp.MustCompile(`(?s)<[a-z]+[^<>]*data-slot="` + regexp.QuoteMeta(dataSlot) + `"[^<>]*>`)
	tag := tagRe.FindString(html)
	require.NotEmpty(t, tag, "no element with data-slot=%q found in: %s", dataSlot, html)
	classRe := regexp.MustCompile(`class="([^"]*)"`)
	m := classRe.FindStringSubmatch(tag)
	require.NotNil(t, m, "no class attribute on data-slot=%q element: %s", dataSlot, tag)
	return strings.Fields(m[1])
}

func TestBottomBar(t *testing.T) {
	out := render(t, context.Background(), Props{Label: "App"})
	a := assert.New(t)
	a.Contains(out, `data-slot="bottombar"`)
	a.Contains(out, `aria-label="App"`)

	tokens := classTokensFor(t, out, "bottombar")
	tokenSet := map[string]bool{}
	for _, tok := range tokens {
		tokenSet[tok] = true
	}
	for _, want := range []string{
		"docked:hidden",
		"flex-none",
		"h-(--bottombar-height)",
		"pb-(--bottombar-inset)",
		"in-data-[keyboard-open]:hidden",
		"relative",
		"z-60",
		"border-t",
		"bg-background",
	} {
		a.True(tokenSet[want], "expected class token %q in %v", want, tokens)
	}
	for _, token := range tokens {
		a.NotContains(token, "before:")
		a.NotContains(token, "shadow-")
		a.NotContains(token, "backdrop-blur")
	}
}

func TestBottomBarRendersChildren(t *testing.T) {
	ctx := templ.WithChildren(context.Background(), templ.Raw(`<span>hello</span>`))
	out := render(t, ctx, Props{Label: "App"})
	assert.Contains(t, out, "<span>hello</span>")
}

func TestBottomBarCustomClassMerges(t *testing.T) {
	out := render(t, context.Background(), Props{Class: "gap-4", Label: "App"})
	tokens := classTokensFor(t, out, "bottombar")
	tokenSet := map[string]bool{}
	for _, tok := range tokens {
		tokenSet[tok] = true
	}
	assert.True(t, tokenSet["gap-4"], "expected custom class token in %v", tokens)
}

// TestBottomBarControlClass draws an icon button the way the bar's ☰ and
// Compose are drawn, and holds every ControlClass utility through the merge
// with the button's own: the switch track's fill and foreground, and the
// switch's touch height.
func TestBottomBarControlClass(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, button.ButtonIcon(button.IconProps{Corner: button.IconCornerSquircle, Class: ControlClass, Icon: icons.Menu, Size: button.IconSizeLg}).Render(context.Background(), &buf))
	tokens := classTokensFor(t, buf.String(), "button-icon")
	a := assert.New(t)
	for _, want := range strings.Fields(ControlClass) {
		a.Contains(tokens, want)
	}
	a.Contains(tokens, "size-9")
	a.Contains(tokens, "max-docked:min-h-11")
	a.NotContains(tokens, "text-muted-foreground")
	a.NotContains(tokens, "border")
}
