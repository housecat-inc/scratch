package codex

import (
	"context"
	"io"
	"net/url"
	"strings"

	"github.com/a-h/templ"
)

// pageContextSlot is the composer's context line. A chat on no page of the
// app, the full-page one, has it too: it says there is no page.
func pageContextSlot(in ChatIn) templ.Component {
	return pageContext(in)
}

// pageContextKind is the kind of page at href, a page pageContextURL
// answered: what page_context_core.ts calls it, which picks the line's icon.
func pageContextKind(href string) string {
	u, err := url.Parse(href)
	switch {
	case href == "" || err != nil:
		return "none"
	case u.Path != "/mail" && u.Path != "/mail/":
		return "thread"
	case u.Query().Get("q") != "":
		return "search"
	}
	return "mailbox"
}

func pageContextTitle(href string, paused bool) string {
	if paused {
		return "Page sharing is off: the agent isn't told which page you're on"
	}
	if href == "" {
		return "The agent can't see the page you're on"
	}
	return "The agent knows you're on this page"
}

// PageContextHint names the page at href, a page a swap brings in beside the
// chat, for the composer's context line: the line shows that name as the page
// appears instead of the route's until it asks the server. ctx must carry the
// app's link resolver (WithLinkResolver), as the chat's own does.
func PageContextHint(href string, origins []string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		page := pageContextURL(ChatIn{PageURL: href, LinkPath: "/mail", LinkOrigins: origins})
		if page == "" {
			return nil
		}
		return pageContextHint(page, LinkPreview(ctx, page, origins)).Render(ctx, w)
	})
}

// pageContextLabel is what the line calls the page at href: "No page"
// without one.
func pageContextLabel(ctx context.Context, href string, origins []string) LinkLabel {
	if href == "" {
		return LinkLabel{Label: "No page"}
	}
	return LinkPreview(ctx, href, origins)
}

func pageContextURL(in ChatIn) string {
	u, err := url.Parse(in.PageURL)
	if err != nil || in.linkAttributes(in.PageURL)["href"] == "" {
		return ""
	}
	u.Scheme, u.Host = "", ""
	q := u.Query()
	q.Del("chat")
	q.Del("_partial")
	u.RawQuery = q.Encode()
	return u.String()
}

func contextDetail(value string) string {
	if value == "" {
		return ""
	}
	return " · " + value
}

func MailContextKey(href string, origins []string) string {
	in := ChatIn{PageURL: href, LinkPath: "/mail", LinkOrigins: origins}
	normalized := pageContextURL(in)
	if normalized == "" {
		return ""
	}
	u, err := url.Parse(normalized)
	if err != nil {
		return ""
	}
	u.Fragment, u.RawFragment = "", ""
	q := u.Query()
	account := strings.ToLower(strings.TrimSpace(q.Get("account")))
	if u.Path != "/mail" && u.Path != "/mail/" {
		q = url.Values{}
	} else {
		u.Path = "/mail"
		q.Del("back")
	}
	if account != "" {
		q.Set("account", account)
	} else {
		q.Del("account")
	}
	u.RawQuery = q.Encode()
	return u.String()
}

type (
	lastContextKey      struct{}
	LastContextResolver func(context.Context, string) string
)

func WithLastContext(ctx context.Context, resolve LastContextResolver) context.Context {
	return context.WithValue(ctx, lastContextKey{}, resolve)
}

func lastContext(ctx context.Context, in ChatIn) string {
	resolve, _ := ctx.Value(lastContextKey{}).(LastContextResolver)
	if resolve == nil {
		return ""
	}
	return resolve(ctx, in.SelectedID)
}

// ContextBaseline is the codex:context-baseline event's detail, which the
// chat's queue sends in its HX-Trigger header: the mail context key the
// thread last sent, the one the page context hides its chip for.
type ContextBaseline struct {
	Key    string `json:"key"`
	Thread string `json:"thread"`
}
