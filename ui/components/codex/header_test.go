package codex

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatHeader(t *testing.T) {
	tests := []struct {
		_name    string
		in       ChatIn
		contains []string
		notIn    []string
	}{
		{
			_name: "a new chat offers no new chat button and no details",
			in:    ChatIn{ID: "mail-chat-rail-content", NewChatURL: "/mail?chat=new"},
			notIn: []string{"data-chat-new", "Chat details"},
		},
		{
			_name: "a started chat offers a new chat button the mail rail intercepts",
			in:    ChatIn{ID: "mail-chat-rail-content", NewChatURL: "/mail?chat=new", SelectedID: "t1"},
			contains: []string{
				`href="/mail?chat=new"`,
				`data-chat-id="new"`,
				`data-chat-new`,
				`data-chat-open`,
				`aria-label="New chat"`,
			},
		},
		{
			_name: "the /codex page, which has no new chat url, has no new chat button",
			in:    ChatIn{ID: "codex-content", SelectedID: "t1"},
			notIn: []string{"data-chat-new"},
		},
		{
			_name: "model and tokens sit in a hover popover behind an info button",
			in:    ChatIn{ID: "mail-chat-rail-content", Model: "gpt-test", SelectedID: "t1", Status: "waiting", TokenCount: "1234"},
			contains: []string{
				`popovertarget="mail-chat-rail-content-details"`,
				`aria-label="Chat details"`,
				`data-open-on-hover`,
				`id="mail-chat-rail-content-details"`,
				`<dd data-chat-model-name>gpt-test</dd>`,
				`<dd data-chat-token-count>1234</dd>`,
				`data-chat-status="waiting"`,
			},
			notIn: []string{`role="status"`, "Needs input"},
		},
		{
			_name:    "a chat without reported usage still lists its tokens",
			in:       ChatIn{ID: "mail-chat-rail-content", Model: "gpt-test", SelectedID: "t1"},
			contains: []string{`<dd data-chat-model-name>gpt-test</dd>`, `<dd data-chat-token-count>None yet</dd>`},
		},
		{
			_name: "a chat with neither model nor tokens has no details button",
			in:    ChatIn{ID: "codex-content", SelectedID: "t1"},
			notIn: []string{"Chat details", "data-chat-model"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(ChatContents(tt.in).Render(context.Background(), &buf))
			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}
