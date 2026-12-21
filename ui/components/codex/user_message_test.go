package codex

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	outgoingArticle = regexp.MustCompile(`(?s)<template data-outgoing-template="message">.*?(<article .*?</article>)`)
	serverArticle   = regexp.MustCompile(`(?s)<article [^>]*aria-label="You".*?</article>`)
	serverID        = regexp.MustCompile(` id="codex-message-[^"]*"`)
)

func renderHTML(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(ctx, &buf))
	return buf.String()
}

func withText(text string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, templ.EscapeString(text))
		return err
	})
}

// fillUserMessage does to rendered markup what Outgoing's script does to a
// cloned bubble: set the text of its user-message-text slot.
func fillUserMessage(html string, text string) string {
	return strings.Replace(html, `data-slot="user-message-text"></div>`, `data-slot="user-message-text">`+templ.EscapeString(text)+`</div>`, 1)
}

// TestUserMessageOptimisticMatchesServer guards the optimistic bubble against
// drifting from the transcript's: once its text is set, it is the markup the
// server draws for that message, bar the server's ids.
func TestUserMessageOptimisticMatchesServer(t *testing.T) {
	const text = "hi <there>"
	tests := []struct {
		_name string
		in    func(t *testing.T) string
		out   func(t *testing.T) string
	}{
		{
			_name: "an empty UserMessage filled through its slot matches one rendered with the text",
			in: func(t *testing.T) string {
				return fillUserMessage(renderHTML(t, context.Background(), UserMessage(nil)), text)
			},
			out: func(t *testing.T) string {
				return renderHTML(t, templ.WithChildren(context.Background(), withText(text)), UserMessage(nil))
			},
		},
		{
			_name: "Outgoing's bubble filled through its slot matches TurnView's message",
			in: func(t *testing.T) string {
				match := outgoingArticle.FindStringSubmatch(renderHTML(t, context.Background(), Outgoing(ChatIn{})))
				require.New(t).NotNil(match)
				return fillUserMessage(match[1], text)
			},
			out: func(t *testing.T) string {
				html := renderHTML(t, context.Background(), TurnView(ChatTurn{ID: "chat/t1", Prompt: []ChatItem{{ID: "chat/t1/prompt", Text: text}}, Status: "completed"}, false))
				article := serverArticle.FindString(html)
				require.New(t).NotEmpty(article)
				return serverID.ReplaceAllString(article, "")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out(t), tt.in(t))
		})
	}
}
