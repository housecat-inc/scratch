package codex

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPageContextURL(t *testing.T) {
	for _, tt := range []struct{ name, input, want string }{
		{"mailbox", "/mail?chat=new&account=a%40b.com&view=IMPORTANT&_partial=1", "/mail?account=a%40b.com&view=IMPORTANT"},
		{"thread", "https://mail.housecat.com/mail/one?chat=two&back=%2Fmail%3Fview%3DIMPORTANT#message", "/mail/one?back=%2Fmail%3Fview%3DIMPORTANT#message"},
		{"external", "https://other.exe.xyz/mail/one", ""},
		{"credentials", "https://user@mail.housecat.com/mail/one", ""},
		{"wrong route", "/contacts", ""},
		{"script", "javascript:alert(1)", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, pageContextURL(ChatIn{PageURL: tt.input, LinkPath: "/mail", LinkOrigins: []string{"https://mail.housecat.com"}}))
		})
	}
	var html bytes.Buffer
	require.NoError(t, Composer(ChatIn{PageURL: "/mail?view=IMPORTANT", LinkPath: "/mail", LinkTarget: "[data-mail-content]"}).Render(context.Background(), &html))
	require.Contains(t, html.String(), ">Correspondence</span>")
	require.Contains(t, html.String(), `data-kind="mailbox"`)
	require.NotContains(t, html.String(), "Remove current page from message")
	html.Reset()
	require.NoError(t, Composer(ChatIn{}).Render(context.Background(), &html))
	require.Contains(t, html.String(), `data-kind="none"`, "a chat on no page of the app has the line too")
	require.Contains(t, html.String(), ">No page</span>")
}

func TestPageContextKind(t *testing.T) {
	for href, want := range map[string]string{
		"":                         "none",
		"/mail":                    "mailbox",
		"/mail?view=IMPORTANT":     "mailbox",
		"/mail?q=budget&view=SENT": "search",
		"/mail/one?account=a":      "thread",
	} {
		require.Equal(t, want, pageContextKind(href), href)
	}
}

func TestMailContextKey(t *testing.T) {
	for _, tt := range []struct{ name, url, want string }{
		{"thread account", "https://mail.housecat.com/mail/one?account=A%40b.com&view=IMPORTANT&back=%2Fmail&chat=one#message", "/mail/one?account=a%40b.com"},
		{"mailbox filters", "/mail?account=a%40b.com&view=IMPORTANT&q=hello&chat=new", "/mail?account=a%40b.com&q=hello&view=IMPORTANT"},
		{"external", "https://other.exe.xyz/mail/one", ""},
		{"credentials", "https://user@mail.housecat.com/mail/one", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, MailContextKey(tt.url, []string{"https://mail.housecat.com"}))
		})
	}
}
