package chatcomposer

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

func render(t *testing.T, props Props) string {
	t.Helper()
	r := require.New(t)
	var buf bytes.Buffer
	err := Composer(props).Render(context.Background(), &buf)
	r.NoError(err)
	return buf.String()
}

func twoModelOptions() []ModelOption {
	return []ModelOption{
		{Label: "GPT-5", Provider: ProviderOpenAI, Value: "gpt-5"},
		{Label: "GPT-5 mini", Provider: ProviderOpenAI, Value: "gpt-5-mini"},
	}
}

func TestComposer(t *testing.T) {
	tests := []struct {
		_name        string
		props        Props
		wantAbsent   []string
		wantContains []string
		wantCount    map[string]int
	}{
		{
			_name:        "the wrapper carries @container",
			props:        Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{"@container"},
		},
		{
			_name:     "the model select renders exactly once when options are present",
			props:     Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send", ModelOptions: twoModelOptions()},
			wantCount: map[string]int{`name="model"`: 1},
		},
		{
			_name:     "the model select is absent when there are no options",
			props:     Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantCount: map[string]int{`name="model"`: 0},
		},
		{
			_name: "the model selectbox sits in the row under the field, beside Send, and submits as model",
			props: Props{ID: "chat", Model: "gpt-5-mini", SelectedID: "t1", SubmitURL: "/send", ModelOptions: twoModelOptions()},
			wantAbsent: []string{
				"flex-wrap",
				"order-2",
				"order-3",
				"max-w-36",
				"<select",
			},
			wantContains: []string{
				`<div data-slot="input-pill-stack"`,
				`<div data-slot="input-pill-below"`,
				`<input type="hidden" name="model" value="gpt-5-mini" autocomplete="off" data-slot="selectbox-input">`,
				`aria-label="Model"`,
				`data-slot="selectbox-trigger" data-size="sm"`,
				`aria-label="OpenAI"`,
			},
		},
		{
			_name:        "without options the row under the field holds Send alone",
			props:        Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantAbsent:   []string{"selectbox"},
			wantContains: []string{`<div data-slot="input-pill-stack"`, `<div data-slot="input-pill-below"`},
		},
		{
			_name: "the submit label carries the live sending/queue/send readout",
			props: Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{
				`data.sending ? &#39;Sending…&#39; : data.working ? &#39;Queue message&#39; : &#39;Send&#39;`,
				"data-prompt-submit-label",
				"sr-only",
				"@md:not-sr-only",
			},
			wantCount: map[string]int{
				`data.sending ? &#39;Sending…&#39; : data.working ? &#39;Queue message&#39; : &#39;Send&#39;`: 2,
			},
		},
		{
			_name: "send and stop are labelled by tooltips, not native titles",
			props: Props{ID: "chat", SelectedID: "t1", StopURL: "/stop", SubmitURL: "/send"},
			wantAbsent: []string{
				"title=",
				"hx-live:title",
			},
			wantContains: []string{
				`<span role="tooltip" class="`,
				`hx-live:text="data.sending ? &#39;Sending…&#39; : data.working ? &#39;Queue message&#39; : &#39;Send&#39;">Send</span>`,
				`data-slot="tooltip-popup">Stop</span>`,
				`aria-label="Stop"`,
			},
			wantCount: map[string]int{`data-slot="tooltip"><span class="contents" data-slot="tooltip-trigger">`: 2},
		},
		{
			_name:        "stop draws lucide's square",
			props:        Props{ID: "chat", SelectedID: "t1", StopURL: "/stop", SubmitURL: "/send"},
			wantAbsent:   []string{`<circle cx="12" cy="12" r="10"`},
			wantContains: []string{`<rect width="18" height="18" x="3" y="3" rx="2" />`},
		},
		{
			_name:        "a queued send draws the send arrow stopped at a line, not a moon",
			props:        Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantAbsent:   []string{`<path d="M20.985 12.486`},
			wantContains: []string{`data-prompt-submit-glyph="queue"`, `<path d="M21 5v14" />`},
		},
		{
			_name: "the spinner spins only while working with nothing typed",
			props: Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{
				`class="hidden group-data-[working=true]/composer:group-data-[empty=true]/composer:inline-flex motion-safe:animate-spin" data-prompt-submit-glyph="waiting"`,
				`<path d="M21 12a9 9 0 1 1-6.219-8.56" />`,
			},
		},
		{
			_name: "the send arrow hides only for working, so an idle empty composer keeps it",
			props: Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{
				`class="group-data-[sending=true]/composer:opacity-60 group-data-[working=true]/composer:hidden group-data-[sending=true]/composer:motion-safe:animate-pulse" data-prompt-submit-glyph="send"`,
			},
		},
		{
			_name:        "horizontal padding follows the entry-list edge token",
			props:        Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{"pl-[var(--entry-list-p-l)]", "pr-[var(--entry-list-p-r)]"},
		},
		{
			_name:        "field attributes go on the prompt field",
			props:        Props{FieldAttributes: templ.Attributes{"data-tour-anchor": "chat-input"}, ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{`data-prompt-field data-tour-anchor="chat-input"`},
		},
		{
			_name: "the composer state wiring is present",
			props: Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send"},
			wantContains: []string{
				`data-chat-composer`,
				`data-message=""`,
				`data-sending="false"`,
				`data-working="false"`,
				`data-unavailable="false"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, tt.props)
			for _, want := range tt.wantContains {
				a.Contains(out, want)
			}
			for _, absent := range tt.wantAbsent {
				a.NotContains(out, absent)
			}
			for needle, count := range tt.wantCount {
				a.Equal(count, strings.Count(out, needle), "count of %q in %q", needle, out)
			}
		})
	}
}

// classTokens returns the class list of the first element in markup whose
// class attribute contains the exact token needle, e.g. "@container". It
// fails the test if no such element exists.
func classTokens(t *testing.T, markup, needle string) []string {
	t.Helper()
	r := require.New(t)
	doc, err := html.Parse(strings.NewReader(markup))
	r.NoError(err)

	var tokens []string
	var found bool
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if found {
			return
		}
		if n.Type == html.ElementNode {
			for _, attr := range n.Attr {
				if attr.Key != "class" {
					continue
				}
				for _, token := range strings.Fields(attr.Val) {
					if token == needle {
						tokens = strings.Fields(attr.Val)
						found = true
						return
					}
				}
			}
		}
		for child := n.FirstChild; child != nil && !found; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	r.True(found, "no element with class token %q found in %q", needle, markup)
	return tokens
}

// TestContainerElementCarriesNoMDClasses is the regression guard for the
// container-query split: a container query resolves against the nearest
// ANCESTOR container, never against the element carrying `container-type`
// itself, so the @container element must never also carry an `@md:` class of
// its own -- that combination compiles, renders identically in a single
// snapshot, and silently never responds to width. Asserting that an `@md:`
// class appears somewhere in the output cannot catch that; only checking the
// SAME element the container query would actually be evaluated against can.
func TestContainerElementCarriesNoMDClasses(t *testing.T) {
	a := assert.New(t)
	out := render(t, Props{ID: "chat", SelectedID: "t1", SubmitURL: "/send", ModelOptions: twoModelOptions()})
	for _, token := range classTokens(t, out, "@container") {
		a.False(strings.HasPrefix(token, "@md:"), "the @container element carries %q -- an element is never its own query container, so this class can never take effect", token)
	}
}

// TestSendError pins the markup codex.SendError delegates to, since
// srv/codex.go's out-of-band error responses and several browser tests
// target [data-chat-send-error] and assert its textContent exactly.
func TestSendError(t *testing.T) {
	tests := []struct {
		_name   string
		message string
	}{
		{_name: "empty message renders an empty alert"},
		{_name: "message renders as the alert's text", message: "Unable to send. Please try again."},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(SendError(tt.message).Render(context.Background(), &buf))
			out := buf.String()
			a.Contains(out, `data-chat-send-error`)
			a.Contains(out, `role="alert"`)
			a.Contains(out, ">"+tt.message+"</p>")
		})
	}
}

func TestItemLabel(t *testing.T) {
	tests := []struct {
		_name string
		in    ModelOption
		out   string
	}{
		{_name: "a tail repeating the description is dropped", in: ModelOption{Description: "Most capable", Label: "gpt-6-astra — most capable", Value: "gpt-6-astra"}, out: "gpt-6-astra"},
		{_name: "a tail saying something else is kept", in: ModelOption{Description: "Most capable", Label: "gpt-6-astra — preview", Value: "gpt-6-astra"}, out: "gpt-6-astra — preview"},
		{_name: "a label with no tail is unchanged", in: ModelOption{Description: "Most capable", Label: "gpt-6-astra", Value: "gpt-6-astra"}, out: "gpt-6-astra"},
		{_name: "no description keeps the whole label", in: ModelOption{Label: "gpt-6-astra — most capable", Value: "gpt-6-astra"}, out: "gpt-6-astra — most capable"},
		{_name: "a label naming the lab as well drops only its description", in: ModelOption{Description: "Most capable", Label: "OpenAI — gpt-6-astra — most capable", Value: "gpt-6-astra"}, out: "OpenAI — gpt-6-astra"},
		{_name: "a lab-named label whose tail says something else is kept whole", in: ModelOption{Description: "Most capable", Label: "OpenAI — gpt-6-astra — preview", Value: "gpt-6-astra"}, out: "OpenAI — gpt-6-astra — preview"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out, itemLabel(tt.in))
		})
	}
}
