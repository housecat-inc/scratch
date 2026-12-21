package codex

import (
	"bytes"
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/housecat-inc/scratch/ui/uikit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatLinkChips(t *testing.T) {
	tests := []struct {
		_name, text, want string
		chips, calls      int
	}{
		{"bare", "https://housecat.test/mail/t1?account=a%40example.com#message", "Subject &lt;safe&gt;", 1, 1},
		{"draft review", "[Review](/mail?account=a%40example.com&draft=d1)", "Review", 1, 0},
		{"draft URL", "[/mail?draft=d1](/mail?draft=d1)", "Review draft", 1, 0},
		{"named", "[Useful **label**](/mail/t1)", "Useful <strong>label</strong>", 0, 0},
		{"Gmail action", "[Open email in Gmail](/mail/t1)", "Open email", 0, 0},
		{"formatted Gmail action", "[Open the email in **Gmail**](/mail/t1)", "Open email", 0, 0},
		{"Gmail action case", "[View this thread on GMAIL](/mail/t1)", "Open email", 0, 0},
		{"short Gmail action", "[Open Gmail](/mail/t1)", "Open email", 0, 0},
		{"Gmail subject", "[Gmail pricing update](/mail/t1)", "Gmail pricing update", 0, 0},
		{"external Gmail action", "[Open email in Gmail](https://mail.google.com/mail/u/0/#inbox/FMfcgzABC)", "Open email in Gmail", 0, 0},
		{"external", "https://other.exe.xyz/mail/t1", "other.exe.xyz", 1, 0},
		{"opaque Gmail", "https://mail.google.com/mail/u/0/#inbox/FMfcgzQhWfWkBLpdfddDvNPFRWMXKnvb", "mail.google.com", 1, 0},
		{"named external", "[Open Gmail](https://mail.google.com/mail/u/0/#inbox/FMfcgzABC)", "Open Gmail", 0, 0},
		{"fallback", "/mail?view=IMPORTANT", "Correspondence", 1, 1},
		{"duplicate", "https://housecat.test/mail/t1 https://housecat.test/mail/t1", "Subject &lt;safe&gt;", 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			calls := 0
			ctx := WithLinkResolver(t.Context(), func(_ context.Context, u *url.URL) LinkLabel {
				calls++
				if u.Path == "/mail/t1" {
					return LinkLabel{Label: "Subject <safe>", Context: "Sender"}
				}
				return LinkLabel{}
			})
			in := ChatIn{SelectedID: "one", LinkPath: "/mail", LinkOrigins: []string{"https://housecat.test"}, LinkTarget: "[data-mail-content]"}
			var out bytes.Buffer
			component := uikit.MarkdownWithLinks(tt.text, in.linkAttributes)
			if strings.HasPrefix(tt.text, "/mail?") {
				component = uikit.MarkdownWithLinks("["+tt.text+"]("+tt.text+")", in.linkAttributes)
			}
			require.NoError(t, withLinks(in, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return chatLinkChips(ctx, component).Render(ctx, w) })).Render(ctx, &out))
			assert.Contains(t, out.String(), tt.want)
			assert.Equal(t, tt.chips, strings.Count(out.String(), `data-slot="link-chip"`))
			assert.Equal(t, tt.calls, calls)
			if tt.chips > 0 && tt._name != "external" && tt._name != "opaque Gmail" {
				assert.Contains(t, out.String(), `chat=one`)
				assert.Contains(t, out.String(), `hx-target="[data-mail-content]"`)
			}
		})
	}
}

func TestChatLinkLookupDeadline(t *testing.T) {
	ctx := WithLinkResolver(t.Context(), func(ctx context.Context, _ *url.URL) LinkLabel { <-ctx.Done(); return LinkLabel{} })
	in := ChatIn{SelectedID: "one", LinkPath: "/mail"}
	var out bytes.Buffer
	start := time.Now()
	require.NoError(t, withLinks(in, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return chatLinkChips(ctx, uikit.MarkdownWithLinks("[/mail](/mail) [/mail/t1](/mail/t1)", in.linkAttributes)).Render(ctx, w)
	})).Render(ctx, &out))
	assert.Less(t, time.Since(start), time.Second)
	assert.Equal(t, 2, strings.Count(out.String(), `data-slot="link-chip"`))
}

func TestLinkPreview(t *testing.T) {
	tests := []struct {
		_name, href, want string
		calls             int
	}{
		{"local", "https://mail.housecat.com/mail/t1", "Resolved", 1},
		{"relative", "/mail/t1", "Resolved", 1},
		{"external", "https://example.org/path", "example.org", 0},
		{"other vm", "https://other.exe.xyz/mail/t1", "other.exe.xyz", 0},
		{"unsafe", "javascript:alert(1)", "", 0},
		{"credentials", "https://user@mail.housecat.com/mail/t1", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			calls := 0
			ctx := WithLinkResolver(t.Context(), func(context.Context, *url.URL) LinkLabel { calls++; return LinkLabel{Label: "Resolved"} })
			out := LinkPreview(ctx, tt.href, []string{"https://mail.housecat.com"})
			assert.Equal(t, tt.want, out.Label)
			assert.Equal(t, tt.calls, calls)
		})
	}
}

func TestLinkLabelsCachedAcrossTranscriptFrames(t *testing.T) {
	calls := 0
	resolver := func(context.Context, *url.URL) LinkLabel { calls++; return LinkLabel{Label: "Resolved"} }
	ctx := WithLinkResolver(t.Context(), resolver)
	in := ChatIn{SelectedID: "chat", LinkPath: "/mail", Turns: []ChatTurn{{ID: "one", Answer: []ChatItem{{ID: "answer", Text: "[/mail/t1](/mail/t1)"}}}}}
	for range 3 {
		var out bytes.Buffer
		require.NoError(t, ChatContents(in).Render(ctx, &out))
		assert.Contains(t, out.String(), "Resolved")
	}
	assert.Equal(t, 1, calls)
	var out bytes.Buffer
	require.NoError(t, ChatContents(in).Render(WithLinkResolver(t.Context(), resolver), &out))
	assert.Equal(t, 2, calls, "separate requests must not share user-scoped labels")
}
