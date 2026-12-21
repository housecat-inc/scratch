package codex

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApprovalTurnPlacement(t *testing.T) {
	tests := []struct {
		_name  string
		status string
	}{
		{_name: "pending"},
		{_name: "approved", status: "Approved."},
		{_name: "declined", status: "Declined."},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var out bytes.Buffer
			r.NoError(ChatContents(ChatIn{SelectedID: "chat", Turns: []ChatTurn{
				{ID: "chat/first", Status: "completed", Approvals: []ApprovalIn{{ID: "first-approval", CanApprove: true, Status: tt.status}}, Answer: []ChatItem{{ID: "first-answer", Text: "First answer"}}},
				{ID: "chat/second", Status: "completed", Prompt: []ChatItem{{ID: "second-prompt", Text: "Second question"}}},
			}}).Render(context.Background(), &out))
			html := out.String()
			approval := strings.Index(html, `id="codex-approval-first-approval"`)
			answer := strings.Index(html, `id="codex-message-first-answer"`)
			next := strings.Index(html, `data-turn-id="chat/second"`)
			r.Greater(approval, 0)
			a.Less(approval, answer)
			a.Less(answer, next)
			a.Equal(1, strings.Count(html, `data-chat-approval`))
		})
	}
}
