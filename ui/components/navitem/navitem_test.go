package navitem

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/icons"
)

var classAttr = regexp.MustCompile(` class="[^"]*"`)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(context.Background(), &buf))
	return buf.String()
}

// structure drops class attributes, so a case can state the parts a row is
// made of and their order without restating the utilities on each.
func structure(html string) string {
	return classAttr.ReplaceAllString(html, "")
}

func TestNavItem(t *testing.T) {
	empty := ""
	tip := "in:inbox"
	tests := []struct {
		_name    string
		children templ.Component
		in       In
		item     *ItemIn
		out      string
		outHas   []string
		outNone  []string
	}{
		{
			_name: "label only, titled by its label",
			in:    In{Href: "/a", Label: "All"},
			out:   `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="All"><span data-slot="nav-item-label">All</span></a></span>`,
		},
		{
			_name:  "semantic icon",
			in:     In{Href: "/a", Icon: icons.Mail, Label: "All"},
			outHas: []string{`<span data-slot="nav-item-icon" class="size-(--nav-row-icon-size) shrink-0 text-muted-foreground group-aria-[current]/nav-item:text-primary"><svg`, `<path d="m22 7-8.991`},
		},
		{
			_name: "icon component wins over the name",
			in:    In{Href: "/a", Icon: icons.Mail, IconComponent: templ.Raw("<svg></svg>"), Label: "All"},
			out:   `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="All"><span data-slot="nav-item-icon"><svg></svg></span><span data-slot="nav-item-label">All</span></a></span>`,
		},
		{
			_name: "count with id",
			in:    In{Count: "3", CountID: "gm-count-inbox", Href: "/a", Label: "Inbox"},
			out:   `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Inbox"><span data-slot="nav-item-label">Inbox</span><span id="gm-count-inbox" data-slot="nav-item-count">3</span></a></span>`,
		},
		{
			_name: "id-less count",
			in:    In{Count: "2", Href: "/a", Label: "Todo"},
			out:   `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Todo"><span data-slot="nav-item-label">Todo</span><span data-slot="nav-item-count">2</span></a></span>`,
		},
		{
			_name: "an id renders an empty count for the stream to fill",
			in:    In{CountID: "gm-count-L-Label_1", Href: "/a", Label: "Work"},
			out:   `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Work"><span data-slot="nav-item-label">Work</span><span id="gm-count-L-Label_1" data-slot="nav-item-count"></span></a></span>`,
		},
		{
			_name:   "no count",
			in:      In{Href: "/a", Label: "Home"},
			outNone: []string{"nav-item-count"},
		},
		{
			_name:  "an action sits after the link, outside it, over the count",
			in:     In{Action: templ.Raw(`<button>⋮</button>`), CountID: "gm-count-L-Label_1", Href: "/a", Label: "Work"},
			out:    `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Work"><span data-slot="nav-item-label">Work</span><span id="gm-count-L-Label_1" data-slot="nav-item-count"></span></a><span data-slot="nav-item-action"><button>⋮</button></span></span>`,
			outHas: []string{"group/nav-surface", "docked:no-touch:opacity-0", "docked:no-touch:group-hover/nav-surface:opacity-100", "docked:no-touch:group-hover/nav-surface:invisible", "docked:no-touch:group-has-[[aria-expanded=true]]/nav-surface:opacity-100", "touch:select-none"},
		},
		{
			_name:   "a row without an action draws no slot for one",
			in:      In{CountID: "gm-count-L-Label_1", Href: "/a", Label: "Work"},
			outNone: []string{"nav-item-action", "group/nav-surface", "nav-surface:invisible"},
		},
		{
			_name:   "nil tooltip",
			in:      In{Href: "/a", Label: "Home"},
			outNone: []string{`data-slot="tooltip"`},
		},
		{
			_name:   "empty tooltip still wraps, without a title",
			in:      In{Href: "/a", Label: "Home", Tooltip: &empty},
			outHas:  []string{`<span class="contents" data-slot="tooltip"><span class="contents" data-slot="tooltip-trigger"><span data-slot="nav-item-surface" class=`, `data-side="right"`, `data-slot="tooltip-popup"></span>`},
			outNone: []string{"title="},
		},
		{
			_name:  "tooltip text",
			in:     In{Href: "/a", Label: "Inbox", Tooltip: &tip},
			outHas: []string{`data-slot="tooltip-trigger"`, `data-slot="tooltip-popup">in:inbox</span>`},
		},
		{
			_name:    "children sit against the label, ahead of the count",
			children: templ.Raw(`<span class="dot"></span>`),
			in:       In{Count: "1", Href: "/a", Label: "Chat"},
			out:      `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Chat"><span data-slot="nav-item-label">Chat</span><span class="dot"></span><span data-slot="nav-item-count">1</span></a></span>`,
		},
		{
			_name:    "a tooltip row keeps its children against the label",
			children: templ.Raw(`<i></i>`),
			item:     &ItemIn{NavItem: In{Href: "/a", Label: "Chat", Tooltip: &tip}},
			outHas:   []string{`<span data-slot="nav-item-label" class="min-w-0 flex-1 truncate">Chat</span><i></i></a></span>`},
		},
		{
			_name: "item carries the li id and slot",
			item:  &ItemIn{ID: "recent-chat-1", NavItem: In{Href: "/a", Label: "Chat"}, Slot: "recent-chat"},
			out:   `<li id="recent-chat-1" data-slot="recent-chat"><span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Chat"><span data-slot="nav-item-label">Chat</span></a></span></li>`,
		},
		{
			_name:    "item passes its children on",
			children: templ.Raw(`<i></i>`),
			item:     &ItemIn{NavItem: In{Href: "/a", Label: "Chat"}},
			out:      `<li><span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Chat"><span data-slot="nav-item-label">Chat</span><i></i></a></span></li>`,
		},
		{
			_name: "a collapse-only icon leaves the label leading and waits off the row's start",
			in:    In{Href: "/a", Icon: icons.Chat, IconCollapsedOnly: true, Label: "Chat"},
			outHas: []string{
				`<span data-slot="nav-item-label" class="min-w-0 flex-1 truncate">Chat</span></a><span data-slot="nav-item-collapsed-icon" aria-hidden="true" class="pointer-events-none absolute`,
				"overflow-hidden",
				"translate-x-[calc((var(--nav-row-collapsed)_-_1)_*_100%)]",
				"group-data-resizing/drawer:transition-none",
				"motion-reduce:transition-none",
				"bg-[linear-gradient(var(--nav-row-fill),var(--nav-row-fill))]",
				"<svg",
			},
			outNone: []string{`data-slot="nav-item-icon"`},
		},
		{
			_name:   "no current mark",
			in:      In{Current: CurrentNone, Href: "/a", Label: "Inbox"},
			outNone: []string{"aria-current="},
		},
		{
			_name:   "page marks the row for what fills the main pane",
			in:      In{Current: CurrentPage, Href: "/a", Label: "Inbox"},
			outHas:  []string{`aria-current="page"`, "has-[&gt;[aria-current]]:[--nav-row-fill:var(--color-selected)]"},
			outNone: []string{"gm-label", `class="active"`, `aria-current="true"`},
		},
		{
			_name:   "true marks a row selected in its own list",
			in:      In{Current: CurrentTrue, Href: "/a", Label: "Inbox"},
			outHas:  []string{`aria-current="true"`, "has-[&gt;[aria-current]]:[--nav-row-fill:var(--color-selected)]"},
			outNone: []string{"gm-label", `class="active"`, `aria-current="page"`},
		},
		{
			_name:   "a caller's class wins over the base colour",
			in:      In{Class: "text-muted-foreground", Href: "/a", Label: "All chats"},
			outHas:  []string{"text-muted-foreground"},
			outNone: []string{" text-foreground "},
		},
		{
			_name: "ordered attributes keep their order",
			in: In{
				Attributes: templ.OrderedAttributes{
					{Key: "hx-get", Value: "/a?_partial=1"},
					{Key: "hx-target", Value: "[data-mail-content]"},
					{Key: "data-chat-open", Value: true},
				},
				Href:  "/a",
				Label: "Home",
			},
			out: `<span data-slot="nav-item-surface"><a data-slot="nav-item" href="/a" title="Home" hx-get="/a?_partial=1" hx-target="[data-mail-content]" data-chat-open><span data-slot="nav-item-label">Home</span></a></span>`,
		},
		{
			_name:  "map attributes still work",
			in:     In{Attributes: templ.Attributes{"id": "chat-row"}, Href: "/a", Label: "Chat"},
			outHas: []string{` id="chat-row"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			ctx := context.Background()
			if tt.children != nil {
				ctx = templ.WithChildren(ctx, tt.children)
			}
			var c templ.Component = NavItem(tt.in)
			if tt.item != nil {
				c = Item(*tt.item)
			}
			var buf bytes.Buffer
			require.New(t).NoError(c.Render(ctx, &buf))
			html := buf.String()
			if tt.out != "" {
				a.Equal(structure(tt.out), structure(html))
			}
			for _, s := range tt.outHas {
				a.Contains(html, s)
			}
			for _, s := range tt.outNone {
				a.NotContains(html, s)
			}
		})
	}
}

func TestCountPartKeepsItsID(t *testing.T) {
	a := assert.New(t)
	row := render(t, NavItem(In{Count: "<9>", CountID: "gm-count-SENT", Href: "/a", Label: "Sent"}))
	a.Regexp(`<span id="gm-count-SENT" data-slot="nav-item-count" class="[^"]*">&lt;9&gt;</span></a>`, row)
}

func TestCountOf(t *testing.T) {
	tests := []struct {
		_name string
		in    int
		out   string
	}{
		{_name: "negative", in: -1, out: ""},
		{_name: "zero", in: 0, out: ""},
		{_name: "positive", in: 12, out: "12"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.New(t).Equal(tt.out, CountOf(tt.in))
		})
	}
}
