package uikit

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadEntryTriggerLeavesNestedControlsToThemselves(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var body strings.Builder
	err := ThreadEntry(ThreadEntryProps{
		Actions:          templ.Raw(`<button type="button">Reply</button>`),
		From:             "Noah Zoschke <noah@example.com>",
		HeaderBadge:      "Draft",
		HeaderBadgeAttrs: templ.Attributes{"data-ssr-draft-action": "edit"},
		Kind:             "email",
		Meta:             "Sep 11",
		Snippet:          "Message body",
		Subtitle:         "Open",
		SubtitleHref:     "https://example.com",
		Title:            "Noah Zoschke",
	}).Render(context.Background(), &body)
	r.NoError(err)

	html := body.String()
	a.Contains(html, `data-tui-collapsible="trigger"`)
	a.Contains(html, `data-slot="hc-thread-entry-trigger"`)
	a.NotContains(html, `onclick="event.stopPropagation()"`)
	a.Contains(html, `<span>Sep 11</span>`)
	a.Contains(html, `data-slot="hc-thread-entry-actions" data-own-events`)
	a.NotContains(html, `data-thread-entry-title-expanded data-own-events`)
	a.Contains(html, `data-slot="hc-thread-entry-contact-item" data-own-events`)
	a.Contains(html, `rel="noopener noreferrer" data-own-events`)
	a.Contains(html, `data-slot="hc-thread-entry-collapsed-badge" data-own-events`)
}

// The entry's second column is two rows: sender against date, preview against
// actions. The actions being a sibling of the preview rather than an overlay is
// the whole point -- they take width from it instead of painting over it -- so
// the test pins the nesting, not just that both elements exist.
func TestThreadEntryStacksHeadRowAboveSummaryRow(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var body strings.Builder
	r.NoError(ThreadEntry(ThreadEntryProps{
		Actions: templ.Raw(`<button type="button">Reply</button>`),
		Kind:    "email",
		Meta:    "Sep 11",
		Snippet: "Message body",
		Title:   "Noah Zoschke",
	}).Render(context.Background(), &body))
	html := body.String()

	headRow := strings.Index(html, `data-slot="hc-thread-entry-head-row"`)
	date := strings.Index(html, `data-slot="hc-thread-entry-date"`)
	summary := strings.Index(html, `data-slot="hc-thread-entry-body-summary"`)
	snippet := strings.Index(html, `data-slot="hc-thread-entry-snippet"`)
	actions := strings.Index(html, `data-slot="hc-thread-entry-actions"`)

	r.NotEqual(-1, headRow)
	r.NotEqual(-1, summary)
	a.Less(headRow, date, "the date closes the head row")
	a.Less(date, summary, "the summary row follows the head row")
	a.Less(summary, snippet, "the preview opens the summary row")
	a.Less(snippet, actions, "the actions follow the preview in the same row")

	// Nothing positions the cluster any more, and a row that is not hovered
	// spends no width on it.
	a.NotContains(html, `data-slot="hc-thread-entry-actions-anchor"`)
	a.Contains(html, `[@media(hover:hover)]:w-0`)
	a.Contains(html, `group-hover/hover-actions:[@media(hover:hover)]:w-max`)
	a.Contains(html, `[interpolate-size:allow-keywords]`)
	// The wipe is a size change; a reader asking for less motion gets the
	// reveal without it.
	a.Contains(html, `motion-reduce:transition-none`)
	// The ring's padding comes off at rest: a border box cannot go below its own
	// padding, so keeping it left a 3px edge of a button showing on every row.
	a.Contains(html, `[@media(hover:hover)]:p-0`)
	a.Contains(html, `group-hover/hover-actions:[@media(hover:hover)]:p-[3px]`)
	a.Contains(html, `focus-within:[@media(hover:hover)]:-m-[3px]`)

	// Clipped to nothing, never display:none and never hidden -- those would
	// take the buttons out of the tab order. Keyboard focus on the entry, or on
	// anything inside it, opens it; a mouse click that merely leaves the entry
	// focused does not, which is why this is focus-visible and not focus-within.
	a.NotContains(html, `[@media(hover:hover)]:hidden`)
	a.NotContains(html, `hover-actions:[@media(hover:hover)]:flex`)
	a.NotContains(html, `transition-discrete`)
	// Both group tests, not one: :has() only looks at descendants, so without
	// focus-visible beside it, tabbing onto the entry itself reveals nothing.
	a.Contains(html, `group-focus-visible/hover-actions:[@media(hover:hover)]:w-max`)
	a.Contains(html, `group-has-[:focus-visible]/hover-actions:[@media(hover:hover)]:w-max`)
	a.Contains(html, `focus-within:[@media(hover:hover)]:w-max`)
	// focus-within is scoped to the cluster; against the entry it would pin the
	// cluster open after any mouse click, since the entry keeps focus. The
	// avatar's tooltip has a focus-within of its own, scoped to a disc nothing
	// can focus, which is not this.
	a.NotContains(html, `group-focus-within/hover-actions`)
	a.NotContains(html, `group-focus-within/entry`)
	// The wipe: the clip box is reversed so its start edge is the right one and
	// the overflow it clips is ordinary left overflow, and the inner row keeps
	// its width instead of shrinking to fit.
	a.Contains(html, `dir="rtl" data-slot="hc-thread-entry-actions"`)
	a.Contains(html, `<div class="flex w-max shrink-0 items-center gap-0.5" dir="ltr" data-slot="hc-thread-entry-actions-row">`)
	a.NotContains(html, `justify-end`)
}

// Both branches of the preview are the shut account of the message, so both have
// to go when the entry opens and the lanes take their cell. The summary row used
// to carry that for either branch and cannot any more, because the actions in the
// same row survive expanding; the component branch was left without it, and a
// workflow bubble drew its linked subtitle over its own open body.
func TestThreadEntrySnippetClosesOnExpandWhicheverBranchDrewIt(t *testing.T) {
	tests := []struct {
		_name string
		in    ThreadEntryProps
	}{
		{_name: "plain snippet", in: ThreadEntryProps{Snippet: "Message body"}},
		{_name: "snippet component", in: ThreadEntryProps{SnippetComponent: templ.Raw(`<a href="/x">Meeting notes</a>`)}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var body strings.Builder
			r.NoError(ThreadEntrySnippet(tt.in).Render(context.Background(), &body))
			a.Contains(body.String(), "group-data-[tui-collapsible-state=open]/collapsible:hidden")
		})
	}
}

func TestContact(t *testing.T) {
	tests := []struct {
		_name string
		empty bool
		in    ContactProps
		out   []string
	}{
		{
			_name: "name and email",
			in:    ContactProps{Email: "noah@example.com", Name: "Noah Zoschke"},
			out: []string{
				`data-slot="contact"`,
				`data-slot="contact-name">Noah Zoschke</span>`,
				`data-slot="tooltip"`,
				`role="tooltip"`,
				`>Copy email</span>`,
				`<button type="button"`,
				`data-slot="copy-chip"`,
				`aria-label="Copy email noah@example.com"`,
				`data-copy-value="noah@example.com"`,
				`data-slot="copy-chip-value">noah@example.com</span>`,
				`data-slot="copy-chip-glyph"`,
				`data-slot="copy-chip-copied"`,
				`data-lucide="icon"`,
			},
		},
		{
			_name: "renders nothing for an empty contact",
			in:    ContactProps{Name: "  "},
			out:   nil,
			empty: true,
		},
		{
			_name: "email only",
			in:    ContactProps{Email: "noah@example.com"},
			out: []string{
				`data-slot="copy-chip-value">noah@example.com</span>`,
				`role="tooltip"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var body strings.Builder
			r.NoError(Contact(tt.in).Render(context.Background(), &body))
			html := body.String()
			if tt.empty {
				a.Equal("", html)
				return
			}
			for _, want := range tt.out {
				a.Contains(html, want)
			}
			a.NotContains(html, "<a ")
			a.NotContains(html, `title="`)
			a.NotContains(html, "contact-name></span>")
			if name := strings.TrimSpace(tt.in.Name); name != "" {
				a.Less(strings.Index(html, name), strings.Index(html, "<button"), "the name sits outside the button")
			}
		})
	}
}

// Nothing between two contacts is drawn, and nothing between them is left to
// chance either: the comma and space an address list needs sit in the markup
// between one li and the next, transparent and taking no width, so the browser
// carries them on a copy the way it carries any other character.
func TestThreadEntryContactLaneListsContactsWithoutDrawingSeparators(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var body strings.Builder
	r.NoError(ThreadEntryContactLane("To", []ContactProps{{Email: "a@x.com"}, {Email: "b@x.com"}, {Name: "C"}}).Render(context.Background(), &body))
	html := body.String()
	a.Equal(3, strings.Count(html, `data-slot="contact"`))
	a.Equal(3, strings.Count(html, `data-slot="hc-thread-entry-contact-item"`))
	a.Contains(html, `<ul class="inline list-none" data-slot="hc-thread-entry-contact-list">`)
	a.Contains(html, `data-slot="hc-thread-entry-contact-label">To:</span> <ul`)
	a.Equal(2, strings.Count(html, `<span class="inline-block select-text text-transparent">, </span></span></li><li`))
	// Every mark, without exception: the zero-width box holds its trailing space
	// against collapsing, and holds a mark of more than one word to a single line
	// rather than letting it wrap a word at a time into invisible height.
	a.Equal(
		strings.Count(html, `data-slot="zero-width-mark"`),
		strings.Count(html, `<span class="inline-block w-0 whitespace-pre"`),
	)
}

// No flex box between the lane and the text inside a chip. A flex container makes
// its items block-level, and a selection dragged across block-level boxes is
// serialised with a newline between each, so one flex box anywhere on this path
// is the lane copying as a column instead of an address list.
func TestThreadEntryContactLaneIsInlineAllTheWayDown(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var body strings.Builder
	r.NoError(ThreadEntryContactLane("To", []ContactProps{{Email: "a@x.com", Name: "Ada"}}).Render(context.Background(), &body))
	for _, class := range []string{"flex", "inline-flex"} {
		a.NotRegexp(`class="[^"]*\b`+class+`\b[^"]*"`, body.String(), "a %s box on the path to the address breaks the copy", class)
	}
}

// The text of a lane, in order, is the address list a mail client expects. Tags
// carry no text, so stripping them is what the browser is left holding -- bar the
// name a quote forces out of the selection, which has a case of its own below.
func TestThreadEntryContactLaneReadsAsAnAddressList(t *testing.T) {
	tests := []struct {
		_name string
		in    []ContactProps
		out   string
	}{
		{
			_name: "name and email",
			in:    []ContactProps{{Email: "noah@example.com", Name: "Noah Zoschke"}},
			out:   `To: Noah Zoschke <noah@example.com>`,
		},
		{
			_name: "email only, with no space where a name would have been",
			in:    []ContactProps{{Email: "ops@example.com"}},
			out:   `To: <ops@example.com>`,
		},
		{
			_name: "name only",
			in:    []ContactProps{{Name: "Accounts Payable"}},
			out:   `To: Accounts Payable`,
		},
		{
			_name: "trims the surrounding space",
			in:    []ContactProps{{Email: "  a@x.com  ", Name: "  Ada  "}},
			out:   `To: Ada <a@x.com>`,
		},
		{
			_name: "several contacts, comma and space between each",
			in:    []ContactProps{{Email: "a@x.com", Name: "Ada"}, {Email: "ops@x.com"}, {Email: "b@x.com", Name: "Bo"}},
			out:   `To: Ada <a@x.com>, <ops@x.com>, Bo <b@x.com>`,
		},
		{
			_name: "a name holding a comma is quoted, so it cannot split in two",
			in:    []ContactProps{{Email: "jane@x.com", Name: "Doe, Jane"}},
			out:   `To: "Doe, Jane" <jane@x.com>`,
		},
		{
			_name: "a name holding a quote travels escaped, in place of the one on screen",
			in:    []ContactProps{{Email: "bob@x.com", Name: `Bob "Bobby" Smith`}},
			out:   `To: "Bob \"Bobby\" Smith" <bob@x.com>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var body strings.Builder
			r.NoError(ThreadEntryContactLane("To", tt.in).Render(context.Background(), &body))
			a.Equal(tt.out, textOf(body.String()))
		})
	}
}

// A name carrying a quote cannot be escaped in place -- the escaping would change
// the characters on screen -- so the visible name stands out of the selection and
// the escaped form travels beside it.
func TestThreadEntryContactLaneKeepsAnUncopyableNameOutOfTheSelection(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var body strings.Builder
	r.NoError(ThreadEntryContactLane("To", []ContactProps{{Email: "bob@x.com", Name: `Bob "Bobby" Smith`}}).Render(context.Background(), &body))
	html := body.String()
	a.Contains(html, `select-none" data-slot="contact-name">Bob &#34;Bobby&#34; Smith</span>`)
	a.Contains(html, `>&#34;Bob \&#34;Bobby\&#34; Smith&#34;</span>`)
}

var (
	textOfTag        = regexp.MustCompile(`<[^>]*>`)
	textOfGlyph      = regexp.MustCompile(`(?s)<svg[^>]*>.*?</svg>`)
	textOfUnroutable = regexp.MustCompile(`<span[^>]*select-none[^>]*>[^<]*</span>`)
)

// textOf is what a selection over the markup reaches. That is its text with the
// tags taken out, less two things a selection never picks up: an icon, whose
// markup holds no text but is written over several lines, and anything
// user-select:none holds beyond a selection's reach -- a chip's tooltip label,
// and a display name that had to stand aside so its escaped form could travel in
// its place. The browser applies both rules itself; app/srv's browser test is
// what holds its reading and this one to the same answer.
func textOf(html string) string {
	for _, strip := range []*regexp.Regexp{textOfGlyph, textOfUnroutable, textOfTag} {
		html = strip.ReplaceAllString(html, "")
	}
	return strings.TrimSpace(unescapeHTML(html))
}

func unescapeHTML(s string) string {
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&#34;", `"`, "&amp;", "&").Replace(s)
}
