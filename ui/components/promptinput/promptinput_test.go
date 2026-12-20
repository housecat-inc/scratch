package promptinput

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderPromptInput(t *testing.T, in In) string {
	t.Helper()
	r := require.New(t)
	var buf bytes.Buffer
	err := PromptInput(in).Render(context.Background(), &buf)
	r.NoError(err)
	return buf.String()
}

func marker(attr string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<span `+attr+`="true"></span>`)
		return err
	})
}

// classAttr is Go's tailwind-merge port: it resolves conflicts correctly but
// rebuilds the class string from an internal map, so token order is not
// stable across renders. normalizeClasses replaces every class="..." value
// with its alphabetized token list so two renders can be compared for the
// same set of classes without asserting an order neither TwMerge nor any
// caller depends on.
var classAttr = regexp.MustCompile(`class="([^"]*)"`)

// classTokens counts every class token across the class attributes in html,
// so an assertion names a class exactly, whatever its position in the list.
func classTokens(html string) map[string]int {
	tokens := map[string]int{}
	for _, match := range classAttr.FindAllStringSubmatch(html, -1) {
		for _, token := range strings.Fields(match[1]) {
			tokens[token]++
		}
	}
	return tokens
}

func normalizeClasses(html string) string {
	return classAttr.ReplaceAllStringFunc(html, func(match string) string {
		value := classAttr.FindStringSubmatch(match)[1]
		tokens := strings.Fields(value)
		sort.Strings(tokens)
		return `class="` + strings.Join(tokens, " ") + `"`
	})
}

const baselineOut = `<form data-slot="prompt-input" data-variant="default" class="bg-popover border border-border flex focus-within:border-[color-mix(in_srgb,var(--primary)_45%,var(--border))] gap-2 group/input-pill has-[textarea]:[overflow-clip-margin:8px] has-[textarea]:overflow-clip items-end min-h-pill shadow-[0_1px_2px_rgba(60,64,67,0.10)] squircle-pill squircle-pill-max-[calc(var(--spacing-pill)/2)] w-full" action="/x" data-client-action="submit-on-enter" data-prompt-max-height="160"><textarea data-slot="input-pill-field" class="-me-[100vw] bg-transparent border-0 border-r-[100vw] border-transparent disabled:opacity-50 flex-1 group-data-[variant=search]/input-pill:-ml-9 group-data-[variant=search]/input-pill:pl-9 group-data-[variant=search]/input-pill:pr-3 group-data-[variant=search]/input-pill:py-0 min-w-0 outline-none pl-3 placeholder:text-muted-foreground py-2 resize-none self-stretch text-foreground type-body-200" aria-label="Ask anything..." data-prompt-field name="prompt" placeholder="Ask anything..." required rows="1"></textarea> <div data-slot="input-pill-actions" class="*:pointer-events-auto flex gap-1 items-center p-pill-inset pointer-events-none relative shrink-0 z-10"> <span data-slot="button-surface" class="[&amp;_svg:not([class*=&#39;size-&#39;])]:size-4 [&amp;_svg]:pointer-events-none [&amp;_svg]:shrink-0 aria-invalid:border-destructive aria-invalid:ring-destructive/20 bg-(--button-bg) border-(--button-border) border-[length:var(--button-border-width)] button-size-sm button-variant-default cursor-pointer dark:aria-invalid:ring-destructive/40 dark:has-[[aria-invalid=true]]:ring-destructive/40 disabled:opacity-50 disabled:pointer-events-none focus-visible:border-(--button-border-focus) focus-visible:ring-(--button-ring) focus-visible:ring-2 gap-[var(--button-gap)] h-[var(--spacing-pill-control)] has-[&gt;[hidden]]:hidden has-[:disabled]:opacity-50 has-[:disabled]:pointer-events-none has-[:focus-visible]:border-(--button-border-focus) has-[:focus-visible]:ring-(--button-ring) has-[:focus-visible]:ring-2 has-[[aria-invalid=true]]:border-destructive has-[[aria-invalid=true]]:ring-destructive/20 hover:[text-decoration-line:var(--button-decoration-hover)] hover:bg-(--button-bg-hover) inline-flex isolate items-center justify-center outline-none px-[var(--button-px)] py-[var(--button-py)] relative shadow-(--button-shadow) shrink-0 squircle-pill text-(--button-fg) transition-all type-body-200-medium underline-offset-4 whitespace-nowrap" data-size="sm" data-variant="default"><button class="*:relative *:z-10 [align-items:inherit] [justify-content:inherit] [text-align:inherit] after:absolute after:content-[&#39;&#39;] after:inset-0 after:z-0 flex flex-1 gap-[inherit] min-w-0 outline-none self-stretch" type="submit" data-slot="button" data-prompt-submit data-size="sm" data-variant="default"> <span class="cap-trim supports-text-box:py-1" data-slot="button-label">Send</span> </button></span></div></form>`

func baselineIn() In {
	return In{
		AutoGrow:      true,
		SubmitOnEnter: true,
		Placeholder:   "Ask anything...",
		Attributes:    templ.Attributes{"action": "/x"},
	}
}

// TestPromptInputUnchangedWithoutNewFields is the regression guard for the
// Below/SubmitContent additions: a caller that never sets them must see the
// exact same DOM as before those fields existed. Class attribute values are
// compared as a sorted token set because the underlying tailwind-merge port
// rebuilds them from a map and does not guarantee token order across renders
// -- confirmed by rendering the same In{} three times and observing three
// different orderings of the identical class set.
func TestPromptInputUnchangedWithoutNewFields(t *testing.T) {
	tests := []struct {
		_name string
		in    In
		out   string
	}{
		{
			_name: "In{} without Below or SubmitContent renders exactly as before those fields existed",
			in:    baselineIn(),
			out:   baselineOut,
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := normalizeClasses(renderPromptInput(t, tt.in))
			a.Equal(tt.out, out)
			a.NotContains(out, "flex-wrap")
			a.NotContains(out, "order-2")
			a.NotContains(out, "order-3")
		})
	}
}

// formClass returns the class attribute of the rendered <form>, the pill
// itself, distinct from the submit button's own class a few tags later.
func formClass(t *testing.T, html string) string {
	t.Helper()
	match := classAttr.FindStringSubmatch(html)
	require.New(t).NotNil(match)
	return match[1]
}

// The form and submit button draw eased pill caps using the input pill
// height tokens; the form caps its radius as the textarea grows.
func TestPromptInputPillRadius(t *testing.T) {
	tests := []struct {
		_name string
		in    In
	}{
		{_name: "default pill", in: baselineIn()},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderPromptInput(t, tt.in)
			pillClass := formClass(t, out)
			a.Contains(strings.Fields(pillClass), "squircle-pill")
			a.Contains(strings.Fields(pillClass), "squircle-pill-max-[calc(var(--spacing-pill)/2)]")
			a.Contains(strings.Fields(pillClass), "min-h-pill")
			a.NotContains(pillClass, "rounded-pill")
			a.NotContains(pillClass, "rounded-full")
			tokens := classTokens(out)
			a.Equal(0, tokens["rounded-full"], "the button's SizeSm paints a circle from its own variables, not rounded-full")
			a.Equal(1, tokens["button-size-sm"], "the submit button renders at the small size")
			a.Equal(2, tokens["squircle-pill"], "the form and submit button both have eased pill caps")
			a.Equal(0, tokens["squircle-amt-(--button-squircle-amt)"], "pill geometry does not need an explicit squircle amount")
			a.Equal(1, tokens["h-[var(--spacing-pill-control)]"], "the submit button takes the pill's control height")
			a.Equal(0, tokens["h-[var(--button-h)]"])
		})
	}
}

// TestPromptInputPaddingLivesInsideThePill guards where the pill's spacing
// comes from: the form itself is unpadded, the textarea is the inputpill
// field that pads its own text, and the submit button sits in the inputpill
// actions cluster, whose --spacing-pill-inset is part of the corner's
// geometry. utils.TwMerge would silently keep a stray p-* on the form rather
// than conflict with anything, so assert its absence directly.
func TestPromptInputPaddingLivesInsideThePill(t *testing.T) {
	tests := []struct {
		_name string
		in    In
	}{
		{_name: "default pill", in: baselineIn()},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderPromptInput(t, tt.in)
			pillClass := formClass(t, out)
			for _, token := range strings.Fields(pillClass) {
				a.False(strings.HasPrefix(token, "p-") || strings.HasPrefix(token, "px-") || strings.HasPrefix(token, "py-"), "form carries padding %q", token)
			}
			a.Contains(out, `<textarea data-slot="input-pill-field"`)
			a.Regexp(`<div data-slot="input-pill-actions" class="[^"]*\bp-pill-inset\b[^"]*"> <span data-slot="button-surface"`, out)
		})
	}
}

func TestPromptInputBelowAndSubmitContent(t *testing.T) {
	belowIn := baselineIn()
	belowIn.Below = marker("data-test-below")

	submitIn := baselineIn()
	submitIn.SubmitContent = marker("data-test-submit")

	tests := []struct {
		_name        string
		in           In
		wantContains []string
		wantAbsent   []string
	}{
		{
			_name: "Below stacks under the field in the first column, with Send in the second",
			in:    belowIn,
			wantContains: []string{
				`<div data-slot="input-pill-stack" class="*:data-[slot=input-pill-field]:-mb-[calc(var(--input-pill-below-control,var(--spacing-pill-control))+2*var(--spacing-pill-inset))] *:data-[slot=input-pill-field]:pb-[calc(var(--input-pill-below-control,var(--spacing-pill-control))+2*var(--spacing-pill-inset)+var(--spacing)*2)] flex-1 grid has-[&gt;[data-slot=input-pill-below]_[data-size=xs]]:[--input-pill-below-control:calc(var(--spacing)*6)] min-w-0 self-stretch"><textarea data-slot="input-pill-field"`,
				`</textarea> <div data-slot="input-pill-below" class="*:pointer-events-auto flex gap-1 items-center min-w-0 pl-3 pointer-events-none pr-pill-inset py-pill-inset relative z-10"><span data-test-below="true"></span></div></div>`,
				`<div data-slot="input-pill-actions" class="*:pointer-events-auto flex gap-1 items-center p-pill-inset pointer-events-none relative shrink-0 z-10"> <span data-slot="button-surface"`,
			},
			wantAbsent: []string{"flex-wrap", "order-2", "order-3"},
		},
		{
			_name:        "SubmitContent replaces the plain text label",
			in:           submitIn,
			wantContains: []string{`data-test-submit="true"`},
			wantAbsent:   []string{">Send</button>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := normalizeClasses(renderPromptInput(t, tt.in))
			for _, want := range tt.wantContains {
				a.Contains(out, want)
			}
			for _, absent := range tt.wantAbsent {
				a.NotContains(out, absent)
			}
		})
	}
}

// TestPromptInputSubmitIsButtonComponent guards the promptinput.templ:47
// hand-written submit button's replacement with button.Button: the marker
// Enter-to-send depends on, the shrink-0 the narrow rail depends on, and
// that SubmitAttributes -- the caller's only way to reach the live
// disabled binding -- still lands on the rendered element.
func TestPromptInputSubmitIsButtonComponent(t *testing.T) {
	liveIn := baselineIn()
	liveIn.SubmitAttributes = templ.Attributes{"hx-live:disabled": "!data.message.trim()"}

	tests := []struct {
		_name        string
		in           In
		wantContains []string
	}{
		{
			_name: "submit renders as a button.Button carrying the Enter-to-send marker",
			in:    baselineIn(),
			wantContains: []string{
				`data-slot="button"`,
				`type="submit"`,
				"data-prompt-submit",
				"shrink-0",
			},
		},
		{
			_name:        "SubmitAttributes still reach the button, including an hx-live binding",
			in:           liveIn,
			wantContains: []string{`hx-live:disabled="!data.message.trim()"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderPromptInput(t, tt.in)
			for _, want := range tt.wantContains {
				a.Contains(out, want)
			}
		})
	}
}

// TestPromptInputSubmitOnEnter marks the form with the submit-on-enter client
// action (ui/dom/client_actions.ts), which sends on Enter unless an input
// method is committing text, with no inline handler for the CSP to block.
func TestPromptInputSubmitOnEnter(t *testing.T) {
	a := assert.New(t)
	out := renderPromptInput(t, baselineIn())
	a.Contains(out, `data-client-action="submit-on-enter"`)
	a.NotContains(out, "hx-on:")
	plain := baselineIn()
	plain.SubmitOnEnter = false
	a.NotContains(renderPromptInput(t, plain), "data-client-action")
}

// TestPromptInputSubmitTooltip guards the submit's tooltip: it wraps the
// button only when asked for, carries the caller's live binding on its popup,
// and leaves the button's own accessible name and attributes alone, with no
// native title beside it.
func TestPromptInputSubmitTooltip(t *testing.T) {
	tipped := baselineIn()
	tipped.SubmitTooltip = "Send"
	tipped.SubmitTooltipAttributes = templ.Attributes{"hx-live:text": "data.sending ? 'Sending…' : 'Send'"}

	tests := []struct {
		_name        string
		in           In
		wantAbsent   []string
		wantContains []string
	}{
		{
			_name:      "no tooltip unless one is asked for",
			in:         baselineIn(),
			wantAbsent: []string{`data-slot="tooltip"`, "title="},
		},
		{
			_name:      "the tooltip wraps the submit and tracks the live label on its popup",
			in:         tipped,
			wantAbsent: []string{"title="},
			wantContains: []string{
				`data-slot="tooltip"><span class="contents" data-slot="tooltip-trigger"><span data-slot="button-surface"`,
				"data-prompt-submit",
				`role="tooltip"`,
				`hx-live:text="data.sending ? &#39;Sending…&#39; : &#39;Send&#39;">Send</span>`,
				`<span class="cap-trim supports-text-box:py-1" data-slot="button-label">Send</span>`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderPromptInput(t, tt.in)
			for _, want := range tt.wantContains {
				a.Contains(out, want)
			}
			for _, absent := range tt.wantAbsent {
				a.NotContains(out, absent)
			}
		})
	}
}

const (
	reachMargin  = "*:data-[slot=input-pill-field]:-mb-[calc("
	reachPadding = "*:data-[slot=input-pill-field]:pb-[calc("
)

// reachArm returns the calc inside the one token with prefix, or "" when no
// token carries it.
func reachArm(tokens map[string]int, prefix string) string {
	for token := range tokens {
		if strings.HasPrefix(token, prefix) {
			return strings.TrimSuffix(strings.TrimPrefix(token, prefix), ")]")
		}
	}
	return ""
}

// TestPromptInputFieldReachesUnderTheBelowRow holds the reach rule on the
// rendered field: with a Below row, the field's bottom padding is its
// negative bottom margin plus its own py-2, so the text keeps its padding
// while the field's box runs under the row and takes every press there, and
// one line still lays out at the field's own height. The browser suite
// measures the layout this pair produces; a change to either arm fails here,
// in ui-test, first.
func TestPromptInputFieldReachesUnderTheBelowRow(t *testing.T) {
	below := baselineIn()
	below.Below = marker("data-test-below")
	tests := []struct {
		_name string
		in    In
		out   bool
	}{
		{_name: "a Below row reaches under itself", in: below, out: true},
		{_name: "no Below row, no reach", in: baselineIn(), out: false},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			tokens := classTokens(renderPromptInput(t, tt.in))
			margin, padding := reachArm(tokens, reachMargin), reachArm(tokens, reachPadding)
			a.Equal(tt.out, margin != "", "margin arm %q", margin)
			a.Equal(tt.out, padding != "", "padding arm %q", padding)
			if tt.out {
				a.Equal(margin+"+var(--spacing)*2", padding)
			}
		})
	}
}
