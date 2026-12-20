package codex

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatDeleteConfirm(t *testing.T) {
	tests := []struct {
		_name    string
		in       ChatIn
		contains []string
		notIn    []string
	}{
		{
			_name: "a chat that can be deleted carries a hidden destructive alert",
			in:    ChatIn{DeleteURL: "/codex/threads/t1?surface=mail", ID: "mail-chat-rail-content", SelectedID: "t1"},
			contains: []string{
				`aria-controls="mail-chat-rail-content-delete-confirm"`,
				`data-chat-delete`,
				`id="mail-chat-rail-content-delete-confirm" data-chat-delete-confirm hidden hx-morph-skip`,
				`role="alert"`,
				`Delete this conversation?`,
				`It and its queued messages will be deleted. This cannot be undone.`,
				`hx-delete="/codex/threads/t1?surface=mail"`,
				`hx-disable="this"`,
				`hx-target="#mail-chat-rail-content-delete-error"`,
				`id="mail-chat-rail-content-delete-error"`,
				`data-chat-delete-cancel`,
			},
			notIn: []string{"hx-confirm", "hx-disabled-elt"},
		},
		{
			_name: "a new chat has nothing to delete",
			in:    ChatIn{ID: "codex-content"},
			notIn: []string{"data-chat-delete", `role="alert"`},
		},
		{
			_name: "a chat without a delete url has no confirm",
			in:    ChatIn{ID: "codex-content", SelectedID: "t1"},
			notIn: []string{"data-chat-delete"},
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
