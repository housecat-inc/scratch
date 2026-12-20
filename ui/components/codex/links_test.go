package codex

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChatLinkAttributes(t *testing.T) {
	in := ChatIn{LinkOrigins: []string{"https://mail.housecat.com", "HTTPS://DEV.EXE.XYZ"}, LinkPath: "/mail", LinkPaths: []string{"/files"}, LinkTarget: "[data-mail-content]", SelectedID: "active"}
	tests := []struct {
		_name, href string
		out         map[string]string
	}{
		{"relative", "/mail/t1?account=a%40b.com#message", map[string]string{"data-chat-link": "inherited", "href": "/mail/t1?account=a%40b.com&chat=active#message", "hx-get": "/mail/t1?_partial=1&account=a%40b.com&chat=active", "hx-push-url": "/mail/t1?account=a%40b.com&chat=active#message", "hx-target": "[data-mail-content]", "hx-swap": "innerHTML"}},
		{"production", "https://mail.housecat.com/mail?chat=other", map[string]string{"href": "/mail?chat=other"}},
		{"development", "https://dev.exe.xyz/mail?chat=new", map[string]string{"href": "/mail?chat=new"}},
		{"uppercase origin", "HTTPS://MAIL.HOUSECAT.COM/mail/ThreadID?token=AbC#Message", map[string]string{"data-chat-link": "inherited", "href": "/mail/ThreadID?chat=active&token=AbC#Message", "hx-get": "/mail/ThreadID?_partial=1&chat=active&token=AbC", "hx-push-url": "/mail/ThreadID?chat=active&token=AbC#Message", "hx-target": "[data-mail-content]", "hx-swap": "innerHTML"}},
		{"mixed case origin", "hTtPs://Mail.Housecat.Com/mail?chat=other", map[string]string{"href": "/mail?chat=other"}},
		{"case sensitive path", "HTTPS://MAIL.HOUSECAT.COM/MAIL/t1", nil},
		{"uppercase external origin", "HTTPS://OTHER.EXE.XYZ/mail", map[string]string{"target": "_blank", "rel": "nofollow noopener noreferrer"}},
		{"external", "https://other.exe.xyz/mail", map[string]string{"target": "_blank", "rel": "nofollow noopener noreferrer"}},
		{"host lookalike", "https://mail.housecat.com.example.org/mail", map[string]string{"target": "_blank", "rel": "nofollow noopener noreferrer"}},
		{"credentials", "https://user@mail.housecat.com/mail", map[string]string{"target": "_blank", "rel": "nofollow noopener noreferrer"}},
		{"unsafe scheme", "javascript:alert(1)", nil},
		{"other route", "/mailbox", nil},
		{"file", "/files/report.html", map[string]string{"data-chat-link": "inherited", "href": "/files/report.html?chat=active", "hx-get": "/files/report.html?_partial=1&chat=active", "hx-push-url": "/files/report.html?chat=active", "hx-target": "[data-mail-content]", "hx-swap": "innerHTML"}},
		{"file different chat", "/files/report.html?chat=other", map[string]string{"href": "/files/report.html?chat=other"}},
		{"file download", "/files/report.html?download=1", nil},
		{"file lookalike", "/files-private/report.html", nil},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) { assert.Equal(t, tt.out, in.linkAttributes(tt.href)) })
	}
}

func TestUserMessageContextLabel(t *testing.T) {
	ctx := context.WithValue(context.Background(), linksKey{}, ChatIn{LinkOrigins: []string{"https://mail.housecat.com"}})
	for _, href := range []string{"/mail/thread?account=a%40b.com", "https://mail.housecat.com/mail/thread"} {
		assert.Equal(t, "Question\n\n"+href, userMessageText(ctx, "Question\n\nCurrent page: "+href, ""))
	}
	for _, text := range []string{"Current page: explanation", "Question\n\nCurrent page: https://example.com/mail", "Question\n\nCurrent page: /mail/thread\nMore text", "Question\n\nCurrent page: /mail" + inboxPurposeMarker + "unquoted", "Question\n\nCurrent page: /mail" + inboxPurposeMarker + `"Purpose"` + "\nMore text", "Question\n\nCurrent page: /mail" + inboxPurposeMarker + "null", "Question\n\nCurrent page: /mail" + inboxPurposeMarker + `"Purpose" `, "Question\n\nCurrent page: /mail" + inboxPurposeMarker + `"Purpose" "More"`} {
		assert.Equal(t, text, userMessageText(ctx, text, ""))
	}
}

func TestUserMessageHidesInboxPurpose(t *testing.T) {
	ctx := context.WithValue(context.Background(), linksKey{}, ChatIn{LinkOrigins: []string{"https://mail.housecat.com"}})
	for _, href := range []string{"/mail?view=SAVED%3Areplies", "https://mail.housecat.com/mail?account=a%40b.com&view=SAVED%3Areplies"} {
		text := "Question\n\nCurrent page: " + href + inboxPurposeMarker + `"Questions for me\nfrom \"clients\""`
		assert.Equal(t, "Question\n\n"+href, userMessageText(ctx, text, ""))
	}
}

func TestLinkNormalizationCachePerRender(t *testing.T) {
	calls := 0
	ctx := WithLinkNormalizer(t.Context(), func(href string) string {
		calls++
		if href == "gmail" {
			return "/mail/thread"
		}
		return href
	})
	for render := 1; render <= 2; render++ {
		scoped, cancel := linkRenderContext(ctx)
		for range 3 {
			assert.Equal(t, "/mail/thread", normalizedLink(scoped, "gmail"))
			assert.Equal(t, "unresolved", normalizedLink(scoped, "unresolved"))
		}
		cancel()
		assert.Equal(t, render*2, calls)
	}
}

func TestUserMessageShowsItsPage(t *testing.T) {
	const page = "https://mail.housecat.com/mail?view=SAVED%3Areplies"
	pages := WithPageLoader(context.Background(), func(_ context.Context, chatID string) (map[string]string, error) {
		return map[string]string{"sent-here": page}, nil
	})
	chat := func(clientID string) ChatIn {
		return ChatIn{LinkOrigins: []string{"https://mail.housecat.com"}, LinkPath: "/mail", SelectedID: "chat", Turns: []ChatTurn{{ID: "chat/t1", Prompt: []ChatItem{{ClientID: clientID, ID: "chat/t1/prompt", Text: "What belongs here?"}}, Status: "completed"}}}
	}
	html := renderHTML(t, pages, ChatContents(chat("sent-here")))
	assert.Contains(t, html, "What belongs here?")
	assert.Contains(t, html, `data-slot="link-chip"`)
	assert.Contains(t, html, `title="`+page+`"`)
	assert.NotContains(t, renderHTML(t, pages, ChatContents(chat("sent-elsewhere"))), `data-slot="link-chip"`)
	queued := renderHTML(t, context.Background(), QueueContents([]QueuedMessage{{ID: "1", LinkOrigins: []string{"https://mail.housecat.com"}, Page: page, Prompt: "What belongs here?", Status: "pending", ThreadID: "chat"}}))
	assert.Contains(t, queued, "What belongs here?")
	assert.Contains(t, queued, `data-slot="link-chip"`)
}

func TestNewChatsShowMessagesAsTyped(t *testing.T) {
	const typed = "Question\n\nCurrent page: https://mail.housecat.com/mail/thread"
	for _, history := range []int{HistoryPagesInText, HistoryPagesApart} {
		ctx := context.WithValue(context.Background(), linksKey{}, ChatIn{History: history, LinkOrigins: []string{"https://mail.housecat.com"}})
		want := "Question\n\nhttps://mail.housecat.com/mail/thread"
		if history == HistoryPagesApart {
			want = typed
		}
		assert.Equal(t, want, userMessageText(ctx, typed, ""))
	}
	queued := renderHTML(t, context.Background(), QueueContents([]QueuedMessage{{History: HistoryPagesApart, ID: "1", LinkOrigins: []string{"https://mail.housecat.com"}, Prompt: typed, Status: "pending", ThreadID: "chat"}}))
	assert.Contains(t, queued, "Current page:")
}
