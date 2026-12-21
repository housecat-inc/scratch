package selectbox

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func text(s string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

func withChildren(c templ.Component, children ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, child := range children {
				if err := child.Render(ctx, w); err != nil {
					return err
				}
			}
			return nil
		})
		return c.Render(templ.WithChildren(ctx, body), w)
	})
}

var models = []Entry{
	{Label: "Short", Value: "s"},
	{Label: "A much longer label", Value: "l"},
}

func selectbox(value string) templ.Component {
	return withChildren(Root(RootProps{ID: "m", Items: models, Label: "Model", Name: "model", Value: value}),
		withChildren(Trigger(TriggerProps{}), Value(ValueProps{})),
		withChildren(Positioner(PositionerProps{Align: AlignEnd, Side: SideTop, SideOffset: 6}),
			withChildren(Popup(PopupProps{}),
				withChildren(Item(ItemProps{Value: "s"}), text("Short")),
				withChildren(Item(ItemProps{Description: "Slower", Value: "l"}), text("A much longer label")),
			),
		),
	)
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(context.Background(), &buf))
	return buf.String()
}

func TestSelectbox(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name: "the hidden input submits the chosen value under Name",
			in:    selectbox("l"),
			contains: []string{
				`<input type="hidden" name="model" value="l" autocomplete="off" data-slot="selectbox-input">`,
			},
		},
		{
			_name: "the trigger is a combobox button named by Label that opens the listbox",
			in:    selectbox("s"),
			contains: []string{
				`<button type="button" role="combobox" popovertarget="m-positioner" aria-label="Model" aria-controls="m-popup" aria-expanded="false" aria-haspopup="listbox"`,
				`data-slot="selectbox-trigger"`,
			},
		},
		{
			_name: "the popup is a listbox named by Label inside a top-layer positioner",
			in:    selectbox("s"),
			contains: []string{
				`<div popover="auto" id="m-positioner"`,
				`data-slot="selectbox-positioner" data-align="end" data-side="top" data-side-offset="6"`,
				`<div id="m-popup" role="listbox" aria-label="Model" tabindex="-1"`,
			},
		},
		{
			_name: "items are options and only the chosen one is aria-selected",
			in:    selectbox("l"),
			contains: []string{
				// Options are named so the combobox can point at one with
				// aria-activedescendant, and carry no tabindex: focus stays on
				// the combobox and never reaches them.
				`id="m-item-s" role="option" aria-selected="false"`,
				`id="m-item-l" role="option" aria-selected="true"`,
				`data-value="l" data-selected><span class="type-body-200" data-slot="selectbox-item-text">A much longer label</span>`,
				`data-slot="selectbox-item-description">Slower</span>`,
				`data-slot="selectbox-item-indicator"`,
				`group/listbox-item`,
			},
		},
		{
			_name: "Value stacks every label in one cell and hides all but the chosen one",
			in:    selectbox("s"),
			contains: []string{
				`data-slot="selectbox-value"><span class="invisible col-start-1 row-start-1 data-[selected]:visible" data-value="s"`,
				`<span class="invisible col-start-1 row-start-1 data-[selected]:visible" data-value="s" data-selected>Short</span>`,
				`<span class="invisible col-start-1 row-start-1 data-[selected]:visible" data-value="l" aria-hidden="true">A much longer label</span>`,
			},
		},
		{
			_name: "no part carries a popover slot or a templUI hook",
			in:    selectbox("s"),
			notIn: []string{`data-slot="popover`, "data-tui-", "select-trigger", "select-item", "<select"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, tt.in)
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(out, unwanted)
			}
		})
	}
}

func TestTriggerSize(t *testing.T) {
	type out struct {
		Chevron string
		Classes []string
		Size    string
	}
	tests := []struct {
		_name string
		in    TriggerProps
		out   out
	}{
		{
			_name: "unset is Sm, as tall as a small button",
			in:    TriggerProps{},
			out:   out{Chevron: "14", Classes: []string{"[--listbox-trigger-inset:calc(var(--spacing)*3)]", "gap-1", "h-8", "pr-2", "ps-(--listbox-trigger-inset)"}, Size: "sm"},
		},
		{
			_name: "Sm is the default spelled out",
			in:    TriggerProps{Size: SizeSm},
			out:   out{Chevron: "14", Classes: []string{"[--listbox-trigger-inset:calc(var(--spacing)*3)]", "gap-1", "h-8", "pr-2", "ps-(--listbox-trigger-inset)"}, Size: "sm"},
		},
		{
			_name: "Xs is as tall as an extra-small icon button",
			in:    TriggerProps{Size: SizeXs},
			out:   out{Chevron: "12", Classes: []string{"[--listbox-trigger-inset:calc(var(--spacing)*2)]", "gap-0.5", "h-6", "pr-1.5", "ps-(--listbox-trigger-inset)"}, Size: "xs"},
		},
	}

	sizing := regexp.MustCompile(`^(h|gap|pr|ps)-|^\[--listbox-trigger-inset:`)
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			html := render(t, withChildren(Root(RootProps{ID: "m", Items: models, Label: "Model", Value: "s"}), Trigger(tt.in)))
			trigger := regexp.MustCompile(`<button[^>]*data-slot="selectbox-trigger"[^>]*>`).FindString(html)
			r.NotEmpty(trigger)
			classes := []string{}
			for _, class := range strings.Fields(regexp.MustCompile(`class="([^"]*)"`).FindStringSubmatch(trigger)[1]) {
				if sizing.MatchString(class) {
					classes = append(classes, class)
				}
			}
			got := out{
				Chevron: regexp.MustCompile(`<svg[^>]* width="(\d+)"`).FindStringSubmatch(html)[1],
				Classes: classes,
				Size:    regexp.MustCompile(`data-size="([^"]*)"`).FindStringSubmatch(trigger)[1],
			}
			slices.Sort(got.Classes)
			a.Equal(tt.out, got)
		})
	}
}

func TestTriggerTextLinesUp(t *testing.T) {
	tests := []struct {
		_name string
		in    TriggerProps
		out   []string
	}{
		{_name: "every label starts at the value's left edge", in: TriggerProps{}, out: []string{`data-slot="selectbox-value"`, "text-start"}},
		{_name: "TriggerTextStart undoes the trigger's own start padding", in: TriggerProps{Class: TriggerTextStart, Size: SizeXs}, out: []string{"-ms-(--listbox-trigger-inset)", "ps-(--listbox-trigger-inset)"}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := render(t, withChildren(Root(RootProps{ID: "m", Items: models, Label: "Model", Value: "s"}), withChildren(Trigger(tt.in), Value(ValueProps{}))))
			for _, want := range tt.out {
				a.Contains(html, want)
			}
		})
	}
}

func TestSelect(t *testing.T) {
	days := []Entry{{Label: "Daily", Value: "d"}, {Label: "Weekly", Value: "w"}}
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "a select posts its chosen value under its name and shows that item",
			in:       Select(SelectProps{ID: "repeat", Items: days, Label: "Repeat", Name: "repeat", Value: "w"}),
			contains: []string{`<input type="hidden" name="repeat" value="w"`, `aria-label="Repeat"`, `data-value="w" data-selected>Weekly`, `role="option" aria-selected="true"`, `w-full`, `justify-between`},
			notIn:    []string{`aria-haspopup="listbox" disabled`},
		},
		{
			_name:    "a value not among the items chooses the first, as a native select does",
			in:       Select(SelectProps{ID: "repeat", Items: days, Label: "Repeat", Name: "repeat"}),
			contains: []string{`<input type="hidden" name="repeat" value="d"`},
		},
		{
			_name:    "a disabled select's trigger is disabled, and its value is left out of the form",
			in:       Select(SelectProps{Disabled: true, ID: "repeat", Items: days, Label: "Repeat", Name: "repeat"}),
			contains: []string{`aria-haspopup="listbox" disabled`, `<input type="hidden" name="repeat" value="d" disabled autocomplete="off"`},
		},
		{
			_name:    "a required select uses a validation textarea without blocking implicit submit",
			in:       Select(SelectProps{ID: "repeat", Items: days, Label: "Repeat", Name: "repeat", Placeholder: "Choose", Required: true}),
			contains: []string{`<textarea id="repeat-required" name="repeat" required`, `data-slot="selectbox-input"`, `role="alert" hidden`, `aria-required="true"`},
		},
		{
			_name:    "a placeholder shows while nothing is chosen, and is not an item",
			in:       Select(SelectProps{ID: "repeat", Items: days, Label: "Repeat", Name: "repeat", Placeholder: "Choose"}),
			contains: []string{`<input type="hidden" name="repeat" value=""`, `data-value="" data-selected>Choose`},
			notIn:    []string{`data-value="d" data-selected`, `id="repeat-item-"`},
		},
		{
			_name:    "a value is kept out of the browser's form restore, so a reload can't post what the trigger doesn't show",
			in:       Select(SelectProps{ID: "repeat", Items: days, Label: "Repeat", Name: "repeat"}),
			contains: []string{`data-slot="selectbox-input"`, `autocomplete="off"`},
		},
		{
			_name:    "an error marks the trigger invalid",
			in:       Select(SelectProps{HasError: true, ID: "repeat", Items: days, Label: "Repeat"}),
			contains: []string{`aria-invalid="true"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, tt.in.Render(context.Background(), &buf))
			got := buf.String()
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
}

// TestRequiredSelectAnchorsItsInput covers the Root of a required select: it
// lays out as a positioned block, not contents, so the validated input sits
// under the trigger. Its classes are checked as tokens, in whatever order
// TwMerge leaves them.
func TestRequiredSelectAnchorsItsInput(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Select(SelectProps{ID: "repeat", Items: []Entry{{Label: "Daily", Value: "d"}}, Label: "Repeat", Name: "repeat", Placeholder: "Choose", Required: true}).Render(context.Background(), &buf))
	m := regexp.MustCompile(`<div class="([^"]*)" data-slot="selectbox">`).FindStringSubmatch(buf.String())
	require.NotNil(t, m)
	classes := strings.Fields(m[1])
	assert.Contains(t, classes, "block")
	assert.Contains(t, classes, "relative")
	assert.NotContains(t, classes, "contents")
}

func TestRequiredSelectTriggerDisabledAttributes(t *testing.T) {
	html := render(t, Select(SelectProps{Attributes: templ.Attributes{"disabled": true}, ID: "disabled", Label: "Choice", Name: "choice", Placeholder: "Choose", Required: true}))
	require.Regexp(t, `<textarea[^>]*required disabled`, html)
	require.Contains(t, html, `data-slot="control-validation-error"`)
}
