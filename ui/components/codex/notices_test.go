package codex

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNoticeTimeline(t *testing.T) {
	for _, count := range []int{2, 3} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			r := require.New(t)
			turns := []ChatTurn{
				{ID: "first", Status: "completed", StartedAt: time.Unix(10, 0)},
				{ID: "second", Status: "completed", StartedAt: time.Unix(30, 0)},
				{ID: "third", Status: "completed", StartedAt: time.Unix(40, 0)},
			}
			in := ChatIn{SelectedID: "chat", Turns: turns[:count], Notices: []ChatNotice{
				{ID: "queued", Action: "draft_approved", Label: "Email queued for sending", Time: time.Unix(24, 0)},
				{ID: "later", Label: "Email sent", Time: time.Unix(25, 0)},
				{ID: "discard", Label: "Draft discarded", Time: time.Unix(20, 0)},
				{ID: "discard", Label: "Draft discarded", Time: time.Unix(20, 0)},
			}}
			var b bytes.Buffer
			r.NoError(ChatContents(in).Render(context.Background(), &b))
			html := b.String()
			first := strings.Index(html, `data-turn-id="first"`)
			discard := strings.Index(html, `id="chat-activity-discard"`)
			later := strings.Index(html, `id="chat-activity-later"`)
			second := strings.Index(html, `data-turn-id="second"`)
			r.Greater(first, -1)
			r.Less(first, discard)
			r.Less(discard, later)
			r.Less(later, second)
			r.Equal(1, strings.Count(html, `id="chat-activity-discard"`))
			r.NotContains(html, `id="chat-activity-queued"`)
			r.NotContains(html, "Email queued for sending")
			r.Contains(html, `space-y-3 rounded-md border border-amber-500/40 p-4`)
		})
	}
}

func TestNoticeMissingTurnTime(t *testing.T) {
	in := ChatIn{Turns: []ChatTurn{{ID: "old"}, {ID: "new", StartedAt: time.Unix(30, 0)}}, Notices: []ChatNotice{{ID: "discard", Time: time.Unix(20, 0)}}}
	r := require.New(t)
	positions := in.noticePositions()
	r.Empty(positions[0])
	r.Len(positions[1], 1)
	r.Empty(positions[2])
}
