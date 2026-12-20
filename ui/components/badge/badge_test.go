package badge

import (
	"bytes"
	"context"
	"html"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/button"
	"github.com/housecat-inc/scratch/ui/icons"
)

func TestBadge(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		excludes []string
	}{
		{_name: "no variant is neutral", in: Props{}, contains: []string{`data-variant="neutral"`, `bg-muted`, `text-muted-foreground`}},
		{_name: "success takes the success tint", in: Props{Variant: VariantSuccess}, contains: []string{`data-variant="success"`, `bg-success/12`, `text-success`}},
		{_name: "danger takes the destructive tint", in: Props{Variant: VariantDanger}, contains: []string{`bg-destructive/10`, `text-destructive`}},
		{_name: "an icon draws before the label", in: Props{Icon: icons.Checked, Variant: VariantInfo}, contains: []string{`bg-info/12`, `text-info`, `<svg`}},
		{_name: "own colours go into its style as given, in place of a variant", in: Props{Background: "#1e53b8", Foreground: "var(--tint-red)"}, contains: []string{`style="--badge-bg:#1e53b8;--badge-fg:var(--tint-red);"`, `bg-(--badge-bg)`, `text-(--badge-fg)`}, excludes: []string{`data-variant`, `bg-muted`, `text-muted-foreground`}},
		{_name: "a background alone keeps the neutral text", in: Props{Background: "rgb(30 83 184)"}, contains: []string{`style="--badge-bg:rgb(30 83 184);"`, `bg-(--badge-bg)`, `text-muted-foreground`}, excludes: []string{`data-variant`, `--badge-fg`}},
		{_name: "a badge without colours has no style", in: Props{}, excludes: []string{`style=`}},
		{_name: "the default size is 20px", in: Props{}, contains: []string{`data-size="default"`, `h-5`, `px-2`}},
		{_name: "the small size is 18px", in: Props{Size: SizeSm}, contains: []string{`data-size="sm"`, `h-[18px]`, `px-[7px]`}, excludes: []string{`h-5`}},
		{_name: "a logo draws after the icon, before the label", in: Props{Icon: icons.Agreement, Logo: "/logo.png"}, contains: []string{`</svg><img class="size-3.5 shrink-0 rounded-[4px] bg-white/70 object-cover" src="/logo.png" alt="">Acme</span>`}},
		{_name: "a data-slot replaces the badge's own", in: Props{Attributes: templ.Attributes{"data-slot": "label-chip"}}, contains: []string{`data-slot="label-chip"`}, excludes: []string{`data-slot="badge"`}},
		{_name: "a plain badge in a link draws a native pill", in: Props{}, contains: []string{`in-[:any-link]:rounded-full`}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			out := render(t, tt.in, "Acme")
			for _, want := range tt.contains {
				assert.Contains(t, out, want)
			}
			for _, unwanted := range tt.excludes {
				assert.NotContains(t, out, unwanted)
			}
		})
	}
}

// A linked badge is Button's shape: the surface paints the pill and its
// hover and focus, and the link inside, stretched over it, is the badge,
// with the hooks and id a caller gives it.
func TestBadgeLink(t *testing.T) {
	out := render(t, Props{
		Attributes: templ.Attributes{"aria-label": "CRM: Acme", "onclick": "event.stopPropagation()"},
		Class:      "max-w-[140px]",
		Background: "var(--tint-green)",
		Foreground: "var(--tint-green-foreground)",
		Href:       "https://crm.example/acme",
		ID:         "acme",
		Target:     "_blank",
	}, "Acme")
	a := assert.New(t)
	a.True(strings.HasPrefix(out, `<span data-slot="badge-surface" data-size="default" style="--badge-bg:var(--tint-green);--badge-fg:var(--tint-green-foreground);" class="`))
	surface := classTokens(t, out, `data-slot="badge-surface"`)
	a.Subset(surface, []string{"squircle-pill", "relative", "isolate", "max-w-[140px]", "bg-(--badge-bg)", "text-(--badge-fg)", "hover:bg-[color-mix(in_oklab,var(--badge-bg),currentColor_10%)]", "has-[:focus-visible]:ring-2", "has-[:focus-visible]:ring-ring"})
	a.NotContains(surface, "in-[:any-link]:rounded-full", "the pill is outside the link, so the worklet paints it")
	a.Contains(out, `<a id="acme" href="https://crm.example/acme" target="_blank" rel="noopener" class="`+html.EscapeString(button.StretchedControlClass)+` static overflow-hidden" data-slot="badge" aria-label="CRM: Acme" onclick="event.stopPropagation()">Acme</a></span>`)

	a.NotContains(render(t, Props{Href: "/companies/1"}, "Acme"), `rel=`, "a link in the same tab needs no rel")
	a.NotContains(render(t, Props{Href: "javascript:alert(1)"}, "Acme"), `javascript:`)
}

func TestBadgeRejects(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		err   string
	}{
		{_name: "colours and a variant", in: Props{Foreground: "red", Variant: VariantDanger}, err: `badge has colours of its own and variant "danger"; a badge takes one`},
		{_name: "a size it does not have", in: Props{Size: "lg"}, err: `badge size "lg" is not one of [default sm]`},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var buf bytes.Buffer
			require.EqualError(t, Badge(tt.in).Render(context.Background(), &buf), tt.err)
			assert.Empty(t, buf.String(), "nothing renders")
		})
	}
}

func render(t *testing.T, p Props, label string) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, Badge(p).Render(templ.WithChildren(context.Background(), templ.Raw(label)), &buf))
	return buf.String()
}

func classTokens(t *testing.T, out, marker string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(out, marker)
	require.True(t, ok, "expected %s", marker)
	_, rest, ok = strings.Cut(rest, `class="`)
	require.True(t, ok)
	class, _, _ := strings.Cut(rest, `"`)
	return strings.Fields(class)
}
