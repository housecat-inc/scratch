package uikit

import (
	"context"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/components/button"
	"github.com/housecat-inc/scratch/ui/components/swiperow"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var classAttr = regexp.MustCompile(`class="([^"]*)"`)

func renderedClasses(t *testing.T, c templ.Component) map[string]bool {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(context.Background(), &b))
	out := map[string]bool{}
	for _, m := range classAttr.FindAllStringSubmatch(b.String(), -1) {
		for _, token := range strings.Fields(html.UnescapeString(m[1])) {
			out[token] = true
		}
	}
	return out
}

// TwMerge drops whichever of two conflicting utilities comes first, so an
// arbitrary variant or value it misreads as a conflict vanishes without an
// error. Every utility a row part declares has to reach the page.
func TestMailRowPartsKeepEveryUtility(t *testing.T) {
	tests := []struct {
		_name string
		in    templ.Component
		want  string
		out   []string
	}{
		{_name: "row", in: MailRow(MailRowProps{Unread: true}), want: mailRowClass + " " + swiperow.RowClass},
		{_name: "list", in: MailList(), want: mailListClass},
		{_name: "date", in: MailRowDate(MailRowDateProps{}), want: mailRowDateClass},
		{_name: "actions", in: MailRowActions(), want: mailRowActionsClass + " " + swiperow.TrayClass},
		{_name: "draft badge", in: DraftBadge(DraftBadgeProps{}), want: draftBadgeClass},
		{_name: "star", in: MailRowStar(MailRowStarProps{URL: "/star"}), want: mailRowStarClass},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			got := renderedClasses(t, tt.in)
			var out []string
			for _, token := range strings.Fields(tt.want) {
				if !got[token] {
					out = append(out, token)
				}
			}
			a.Equal(tt.out, out)
		})
	}
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(context.Background(), &b))
	return b.String()
}

func TestHoverActionsPresentation(t *testing.T) {
	tests := []struct {
		_name string
		in    HoverActionsProps
		out   string
		tray  bool
	}{
		{_name: "unset is inline", in: HoverActionsProps{}, out: `data-presentation="inline"`},
		{_name: "inline", in: HoverActionsProps{Presentation: PresentationInline}, out: `data-presentation="inline"`},
		{_name: "swipe", in: HoverActionsProps{Presentation: PresentationSwipe}, out: `data-presentation="swipe"`, tray: true},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := render(t, HoverActions(tt.in))
			a.Contains(html, tt.out)
			a.Equal(tt.tray, strings.Contains(html, `data-swipe-part="tray"`))
			got := renderedClasses(t, HoverActions(tt.in))
			for _, token := range strings.Fields(swiperow.TrayClass) {
				a.Equal(tt.tray, got[token], token)
			}
		})
	}
}

func TestMailRowMoreOnlyAppearsForCompactPointerInput(t *testing.T) {
	out := render(t, MailRowMore())
	assert.Contains(t, out, `data-slot="mail-row-more"`)
	assert.Contains(t, out, `data-swipe-more`)
	assert.Contains(t, out, `max-docked:no-touch:block`)
	assert.Contains(t, out, `max-docked:no-touch:[grid-area:more]`)
	assert.Contains(t, out, `max-docked:no-touch:self-end`)
}

// TestMailRowIsASwipeRow holds every MailRow to a swipe row
// (ui/components/swiperow) at the default thresholds, which a caller's own
// attribute of the same name replaces, and leaves a caller's style its own.
func TestMailRowIsASwipeRow(t *testing.T) {
	tests := []struct {
		_name string
		in    MailRowProps
		out   []string
	}{
		{_name: "defaults", in: MailRowProps{}, out: []string{`data-swipe="closed"`, `data-swipe-commit-at="50"`}},
		{_name: "a caller's threshold wins", in: MailRowProps{Attributes: templ.Attributes{"data-swipe-commit-at": "70"}}, out: []string{`data-swipe="closed"`, `data-swipe-commit-at="70"`}},
		{_name: "a caller's style is its own", in: MailRowProps{Attributes: templ.Attributes{"style": "--x:1"}}, out: []string{`data-swipe="closed"`, `style="--x:1"`}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := render(t, MailRow(tt.in))
			for _, want := range tt.out {
				a.Contains(html, want)
			}
			a.Equal(1, strings.Count(html, "data-swipe-commit-at="), "the threshold is written twice")
			a.NotContains(html, "data-swipe-open-at=", "a row without OpenAt leaves swipe.ts its own")
		})
	}
}

var captionPart = regexp.MustCompile(`data-swipe-part="caption"[^>]*>((?:<span>[^<]*</span>)*)</span>`)

// TestMailRowActionCaptions holds each swipe action to the captions the
// server renders for it: its label, or a shorter one, one per state a
// stateful action can show, or a toggle's off and on.
func TestMailRowActionCaptions(t *testing.T) {
	tests := []struct {
		_name string
		in    MailRowActionProps
		out   []string
	}{
		{_name: "the label", in: MailRowActionProps{Icon: icons.Archive, Label: "Archive"}, out: []string{"Archive"}},
		{_name: "a caption of its own", in: MailRowActionProps{Caption: "Bin", Icon: icons.Delete, Label: "Delete"}, out: []string{"Bin"}},
		{_name: "one per state, in order, a state without one showing its label", in: MailRowActionProps{State: "b", States: []button.IconState{
			{Caption: "→ A", Icon: icons.MarkRead, Label: "Mark a", Name: "a"},
			{Icon: icons.MarkUnread, Label: "Mark b", Name: "b"},
		}}, out: []string{"→ A", "Mark b"}},
		{_name: "a toggle's off and on", in: MailRowActionProps{Caption: "Star", Icon: icons.Starred, Label: "Unstar", PressedCaption: "Unstar"}, out: []string{"Star", "Unstar"}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			m := captionPart.FindAllStringSubmatch(render(t, MailRowAction(tt.in)), -1)
			require.Len(t, m, 1)
			var got []string
			for _, s := range regexp.MustCompile(`<span>([^<]*)</span>`).FindAllStringSubmatch(m[0][1], -1) {
				got = append(got, html.UnescapeString(s[1]))
			}
			assert.Equal(t, tt.out, got)
		})
	}
}
