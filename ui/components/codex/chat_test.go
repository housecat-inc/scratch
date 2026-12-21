package codex

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func TestChatContentsDocumentTitle(t *testing.T) {
	tests := []struct {
		_name string
		in    ChatIn
		out   string
	}{
		{_name: "a chat that owns the page names the tab after itself", in: ChatIn{DocumentTitle: true, ID: "codex-content", SelectedID: "t1", Title: "Fix deploy"}, out: `data-chat-document-title="Fix deploy"`},
		{_name: "a new chat that owns the page names the tab New Chat", in: ChatIn{DocumentTitle: true, ID: "codex-content"}, out: `data-chat-document-title="New Chat"`},
		{_name: "a chat beside a page leaves the tab alone", in: ChatIn{ID: "mail-chat-rail-content", SelectedID: "t1", Title: "Fix deploy"}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(ChatContents(tt.in).Render(context.Background(), &buf))
			if tt.out == "" {
				a.NotContains(buf.String(), "data-chat-document-title")
				return
			}
			a.Contains(buf.String(), tt.out)
		})
	}
}

func TestChatContentsAnswerTourAnchor(t *testing.T) {
	marked := regexp.MustCompile(`id="codex-message-([^"]+)"[^>]*data-tour-anchor="` + AnswerTourAnchor + `"`)
	tests := []struct {
		_name string
		in    []ChatTurn
		out   []string
	}{
		{_name: "a chat still waiting on its reply marks nothing", in: []ChatTurn{{ID: "c/t1", Prompt: []ChatItem{{ID: "p1", Text: "Hi"}}, Status: "inProgress"}}},
		{_name: "the first answer is marked and later ones are not", in: []ChatTurn{
			{Answer: []ChatItem{{ID: "a1", Text: "One"}, {ID: "a2", Text: "Two"}}, ID: "c/t1", Status: "completed"},
			{Answer: []ChatItem{{ID: "a3", Text: "Three"}}, ID: "c/t2", Status: "completed"},
		}, out: []string{"a1"}},
		{_name: "a first turn with no answer leaves the mark to the first that has one", in: []ChatTurn{
			{Error: "Oops", ID: "c/t1", Status: "failed"},
			{Answer: []ChatItem{{ID: "a2", Text: "Two"}}, ID: "c/t2", Status: "completed"},
		}, out: []string{"a2"}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(ChatContents(ChatIn{SelectedID: "c", Turns: tt.in}).Render(context.Background(), &buf))
			var out []string
			for _, m := range marked.FindAllStringSubmatch(buf.String(), -1) {
				out = append(out, m[1])
			}
			a.Equal(tt.out, out)
		})
	}
}

func TestChatStarterPrompts(t *testing.T) {
	tests := []struct {
		_name    string
		in       ChatIn
		contains []string
		notIn    []string
	}{
		{
			_name:    "a new chat in the mail rail offers the cat and the starter prompts",
			in:       ChatIn{ID: "mail-chat-rail-content"},
			contains: []string{`data-slot="new-chat-empty"`, "/assets/img/new-chat-cat.png", `data-slot="chat-suggestions"`, "What would you like to work on?", "What emails do I need to reply to?", "Summarize my inbox", "What emails could I archive?"},
		},
		{
			_name:    "a new chat on its own page offers the same ones",
			in:       ChatIn{ID: "codex-content"},
			contains: []string{`data-slot="chat-suggestions"`, "What would you like to work on?", "What emails do I need to reply to?"},
		},
		{
			_name: "a chat with a thread offers none",
			in:    ChatIn{ID: "mail-chat-rail-content", SelectedID: "t1"},
			notIn: []string{`data-slot="new-chat-empty"`, `data-slot="chat-suggestions"`, "What would you like to work on?"},
		},
		{
			_name: "the block hides on the optimistic bubble and stays hidden once its turn lands",
			in:    ChatIn{ID: "codex-content"},
			contains: []string{
				"group-has-[[data-outgoing]]/chat:hidden",
				"group-has-[[data-chat-entries]:not(:empty)]/chat:hidden",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Chat(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, want := range tt.notIn {
				a.NotContains(buf.String(), want)
			}
		})
	}
}

// The composer is one element. app/srv's message handler swaps it out of band
// with HX-Retarget to the nearest [data-chat-composer] and outerHTML, which
// replaces exactly one node. The starter prompts are not part of it: they sit
// in the transcript, so the swap never draws them again.
func TestComposerRendersOneRoot(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)
	var buf bytes.Buffer
	r.NoError(Composer(ChatIn{ID: "codex-content"}).Render(context.Background(), &buf))
	out := buf.String()
	a.NotContains(out, `data-slot="chat-suggestions"`)

	nodes, err := html.ParseFragment(strings.NewReader(out), &html.Node{Data: "div", DataAtom: atom.Div, Type: html.ElementNode})
	r.NoError(err)
	var roots []string
	for _, node := range nodes {
		if node.Type == html.ElementNode {
			roots = append(roots, node.Data)
		}
	}
	a.Equal([]string{"div"}, roots)
}

// TestChatPanelSync pins hx-sync="replace" on the mail rail's panel root and
// nowhere else. htmx keys its request queue on the source element, and the
// rail's fetch of a chat has no source but its target, the panel, so replace
// makes a newer open abort the one in flight instead of queueing behind it
// and swapping into the panel that one detached. The /codex page's panel
// keeps htmx's queue. htmx reads hx-sync on the element itself, so the
// composer's own sync is untouched.
func TestChatPanelSync(t *testing.T) {
	tests := []struct {
		_name string
		in    ChatIn
		out   string
	}{
		{_name: "the mail rail's panel replaces a fetch in flight", in: ChatIn{ID: MailContentID, SelectedID: "t1"}, out: "replace"},
		{_name: "the codex page's panel keeps htmx's queue", in: ChatIn{ID: "codex-content", SelectedID: "t1"}},
		{_name: "a panel without an id is the codex page's", in: ChatIn{SelectedID: "t1"}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Chat(tt.in).Render(context.Background(), &buf))
			nodes, err := html.ParseFragment(&buf, &html.Node{Data: "div", DataAtom: atom.Div, Type: html.ElementNode})
			r.NoError(err)
			var root *html.Node
			for _, node := range nodes {
				if node.Type == html.ElementNode {
					root = node
					break
				}
			}
			r.NotNil(root)
			a.Equal("section", root.Data)
			out := ""
			for _, attr := range root.Attr {
				if attr.Key == "hx-sync" {
					out = attr.Val
				}
			}
			a.Equal(tt.out, out)
		})
	}
}
