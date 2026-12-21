package codex

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAutomatedNotice(t *testing.T) {
	notice := AutomatedNoticePrefix + "the run finished.\nResults: /vault?workflow_run=1"
	automated := WithAutomatedLoader(context.Background(), func(_ context.Context, chatID string) (map[string]bool, error) {
		return map[string]bool{"notice-send": chatID == "chat"}, nil
	})
	chat := func(clientID, text string) ChatIn {
		return ChatIn{SelectedID: "chat", Turns: []ChatTurn{{ID: "chat/t1", Prompt: []ChatItem{{ClientID: clientID, ID: "chat/t1/prompt", Text: text}}, Status: "completed"}}}
	}
	tests := []struct {
		_name      string
		html       func(t *testing.T) string
		contains   []string
		notContain []string
	}{
		{
			_name:      "server-marked notice renders as automated card",
			html:       func(t *testing.T) string { return renderHTML(t, automated, ChatContents(chat("notice-send", notice))) },
			contains:   []string{`aria-label="Automated notice"`, `data-slot="automated-notice"`, "the run finished.", `id="codex-message-chat/t1/prompt"`},
			notContain: []string{AutomatedNoticePrefix, `aria-label="You"`},
		},
		{
			_name:      "user text with the prefix stays a user message",
			html:       func(t *testing.T) string { return renderHTML(t, automated, ChatContents(chat("user-send", notice))) },
			contains:   []string{`aria-label="You"`, AutomatedNoticePrefix},
			notContain: []string{`data-slot="automated-notice"`},
		},
		{
			_name: "without a loader every prompt is a user message",
			html: func(t *testing.T) string {
				return renderHTML(t, context.Background(), ChatContents(chat("notice-send", notice)))
			},
			contains:   []string{`aria-label="You"`},
			notContain: []string{`data-slot="automated-notice"`},
		},
		{
			_name: "queued notice renders as automated",
			html: func(t *testing.T) string {
				return renderHTML(t, context.Background(), QueueContents([]QueuedMessage{{Automated: true, ID: "1", Prompt: notice, Status: "pending", ThreadID: "chat"}}))
			},
			contains:   []string{`aria-label="Automated notice"`, "Automated notice ·", "Queued", "the run finished.", "border-dashed"},
			notContain: []string{AutomatedNoticePrefix, "bg-selected"},
		},
		{
			_name: "queued user text with the prefix keeps bubble",
			html: func(t *testing.T) string {
				return renderHTML(t, context.Background(), QueueContents([]QueuedMessage{{ID: "1", Prompt: notice, Status: "pending", ThreadID: "chat"}}))
			},
			contains:   []string{`aria-label="You"`, "bg-selected", "ml-auto", AutomatedNoticePrefix},
			notContain: []string{"Automated notice ·", "border-dashed"},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := tt.html(t)
			for _, want := range tt.contains {
				a.Contains(html, want)
			}
			for _, unwanted := range tt.notContain {
				a.NotContains(html, unwanted)
			}
		})
	}
}
