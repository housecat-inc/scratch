package combobox

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/components/button"
	"github.com/housecat-inc/scratch/ui/components/control"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func with(c templ.Component, children ...templ.Component) templ.Component {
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

func text(s string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

var labels = []Entry{{Label: "Clients", Value: "L1"}, {Label: "Receipts", Value: "L2"}, {Label: "Travel", Value: "L3"}}

func fixture(props RootProps, trigger templ.Component) templ.Component {
	items := []templ.Component{}
	for _, e := range labels {
		items = append(items, Item(ItemProps{Label: e.Label, Value: e.Value}))
	}
	return with(Root(props),
		trigger,
		with(Positioner(PositionerProps{Align: AlignEnd}),
			with(Popup(PopupProps{}),
				Input(InputProps{Placeholder: "Label as…"}),
				with(List(ListProps{}), append(items, CreateItem(CreateItemProps{}))...),
				with(Empty(EmptyProps{}), text("No labels")),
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

func TestCombobox(t *testing.T) {
	multiple := RootProps{ID: "c", Items: labels, Label: "Label", Multiple: true, Name: "labels", Value: []string{"L1", "L3"}}
	single := RootProps{ID: "s", Items: labels, Label: "Move to", Name: "to", Value: []string{"L2"}}
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
		// trigger is what the trigger's own <button> tag must carry, so a name
		// on the popup, input or list cannot satisfy it.
		trigger []string
		// tooltip is the exact text of the tooltip popup, when there is one.
		tooltip string
	}{
		{
			_name: "the trigger is a combobox button opening a dialog, named by Label",
			in:    fixture(multiple, Trigger(TriggerProps{})),
			contains: []string{
				`aria-controls="c-popup"`, `aria-expanded="false"`, `aria-haspopup="dialog"`, `aria-label="Label"`,
				`data-slot="combobox-trigger"`, `id="c-trigger"`, `popovertarget="c-positioner"`, `role="combobox"`,
				`<button`,
			},
			trigger: []string{`aria-label="Label"`, `aria-haspopup="dialog"`, `data-slot="combobox-trigger"`, `popovertarget="c-positioner"`, `role="combobox"`},
		},
		{
			_name: "the popup is a dialog holding a combobox input that controls the listbox",
			in:    fixture(multiple, Trigger(TriggerProps{})),
			contains: []string{
				`id="c-popup" role="dialog" aria-label="Label"`,
				`id="c-input" role="combobox" aria-autocomplete="list" aria-controls="c-list" aria-expanded="true" aria-label="Label"`,
				`placeholder="Label as…"`,
				`id="c-list" role="listbox" aria-label="Label" aria-multiselectable="true"`,
				`data-slot="combobox-positioner"`,
			},
		},
		{
			_name:    "a single combobox's list is not multiselectable",
			in:       fixture(single, Trigger(TriggerProps{})),
			contains: []string{`id="s-list" role="listbox" aria-label="Move to"`},
			notIn:    []string{`aria-multiselectable`},
		},
		{
			_name: "items are options selected from Root's Value",
			in:    fixture(multiple, Trigger(TriggerProps{})),
			contains: []string{
				`id="c-item-L1" role="option" aria-selected="true"`,
				`id="c-item-L2" role="option" aria-selected="false"`,
				`data-slot="combobox-item" data-value="L1" data-label="Clients" data-selected`,
				`data-slot="combobox-item-text">Clients</span>`,
				`data-slot="combobox-item-indicator"`,
			},
		},
		{
			_name: "Empty and the create option start hidden; the create option is an option",
			in:    fixture(multiple, Trigger(TriggerProps{})),
			contains: []string{
				`data-slot="combobox-empty" hidden>No labels</div>`,
				`id="c-create" role="option" aria-selected="false"`,
				`data-slot="combobox-create" hidden`,
				`data-slot="combobox-create-query"></span>`,
			},
		},
		{
			_name: "a multiple combobox with Name submits one hidden input per selected value",
			in:    fixture(multiple, Trigger(TriggerProps{})),
			contains: []string{
				`<input type="hidden" name="labels" value="L1" data-slot="combobox-form-value">`,
				`<input type="hidden" name="labels" value="L3" data-slot="combobox-form-value">`,
			},
			notIn: []string{`value="L2" data-slot="combobox-form-value"`},
		},
		{
			_name:    "a single combobox with Name submits exactly one hidden input",
			in:       fixture(single, Trigger(TriggerProps{})),
			contains: []string{`<input type="hidden" name="to" value="L2" data-slot="combobox-form-value">`},
		},
		{
			_name:    "a single combobox with nothing chosen still submits one empty value",
			in:       fixture(RootProps{ID: "e", Label: "Move to", Name: "to"}, Trigger(TriggerProps{})),
			contains: []string{`<input type="hidden" name="to" value="" data-slot="combobox-form-value">`},
		},
		{
			_name: "without Name there are no hidden inputs",
			in:    fixture(RootProps{ID: "n", Label: "Label", Multiple: true, Value: []string{"L1"}}, Trigger(TriggerProps{})),
			notIn: []string{`combobox-form-value`},
		},
		{
			_name: "TriggerField shows the chosen labels joined, with a chevron",
			in:    fixture(multiple, TriggerField(TriggerFieldProps{Placeholder: "Labels"})),
			contains: []string{
				`data-slot="combobox-value" data-placeholder="Labels">Clients, Travel</span>`,
				`role="combobox"`, `data-size="sm"`, `group/listbox-trigger`,
			},
		},
		{
			_name:    "TriggerField shows Placeholder when nothing is chosen",
			in:       fixture(RootProps{ID: "p", Items: labels, Label: "Label", Multiple: true}, TriggerField(TriggerFieldProps{Placeholder: "Labels"})),
			contains: []string{`data-placeholder="Labels">Labels</span>`},
		},
		{
			_name:    "TriggerIcon is the kit's icon button carrying the combobox ARIA, its tooltip Label",
			in:       fixture(multiple, TriggerIcon(button.IconProps{Icon: icons.Label, Size: button.IconSizeMd})),
			contains: []string{`data-slot="tooltip"`},
			trigger:  []string{`aria-label="Label"`, `aria-haspopup="dialog"`, `data-slot="combobox-trigger"`, `popovertarget="c-positioner"`, `role="combobox"`},
			tooltip:  "Label",
		},
		{
			_name:   "TriggerIcon ignores States, which would replace the combobox's name",
			in:      fixture(multiple, TriggerIcon(button.IconProps{Icon: icons.Label, States: []button.IconState{{Icon: icons.Label, Label: "Other", Name: "x"}}})),
			trigger: []string{`aria-label="Label"`, `aria-haspopup="dialog"`, `data-slot="combobox-trigger"`, `popovertarget="c-positioner"`, `role="combobox"`},
			tooltip: "Label",
			notIn:   []string{`Other`},
		},
		{
			_name: "no part carries another component's slot",
			in:    fixture(multiple, TriggerField(TriggerFieldProps{})),
			notIn: []string{`data-slot="selectbox`, `data-slot="menu`, `data-slot="popover`},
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
			if len(tt.trigger) > 0 {
				tag := regexp.MustCompile(`<button[^>]*id="[a-z]-trigger"[^>]*>`).FindString(out)
				require.NotEmpty(t, tag, "no <button> with the trigger id")
				for _, want := range tt.trigger {
					a.Contains(tag, want)
				}
				slots := regexp.MustCompile(`data-slot="([^"]*)"`).FindAllStringSubmatch(tag, -1)
				if a.Len(slots, 1, "the trigger tag has exactly one data-slot") {
					a.Equal("combobox-trigger", slots[0][1])
				}
			}
			if tt.tooltip != "" {
				m := regexp.MustCompile(`data-slot="tooltip-popup"[^>]*>([^<]*)</span>`).FindStringSubmatch(out)
				require.NotNil(t, m, "no tooltip popup")
				a.Equal(tt.tooltip, m[1])
			}
		})
	}
}

func TestPopupScrollsTheListNotItself(t *testing.T) {
	out := render(t, fixture(RootProps{ID: "c", Label: "Label"}, Trigger(TriggerProps{})))
	popup := regexp.MustCompile(`<div id="c-popup"[^>]*>`).FindString(out)
	list := regexp.MustCompile(`<div id="c-list"[^>]*>`).FindString(out)
	a := assert.New(t)
	a.NotContains(popup, "overflow-y-auto")
	a.Contains(popup, "min-w-[max(16rem,var(--anchor-width))]")
	a.Contains(list, "overflow-y-auto")
	a.Contains(list, "max-h-80")
}

func TestSingleKeepsOnlyTheFirstValue(t *testing.T) {
	out := render(t, fixture(RootProps{ID: "s", Items: labels, Label: "Move to", Name: "to", Value: []string{"L1", "L2"}}, TriggerField(TriggerFieldProps{Placeholder: "Pick"})))
	a := assert.New(t)
	a.Contains(out, `id="s-item-L1" role="option" aria-selected="true"`)
	a.Contains(out, `id="s-item-L2" role="option" aria-selected="false"`)
	a.NotContains(out, `data-slot="combobox-value" data-placeholder="Pick">Clients, Receipts`)
	a.Contains(out, `data-slot="combobox-value" data-placeholder="Pick">Clients</span>`)
	a.Equal(1, strings.Count(out, `combobox-form-value`))
	a.Contains(out, `name="to" value="L1" data-slot="combobox-form-value"`)
}

func TestItemIndicator(t *testing.T) {
	root := RootProps{ID: "c", Label: "Label", Multiple: true, Value: []string{"L1"}}
	item := func(indicator Indicator) string {
		out := render(t, with(Root(root), with(List(ListProps{}), Item(ItemProps{Indicator: indicator, Label: "Clients", Value: "L1"}))))
		return regexp.MustCompile(`(?s)<div id="c-item-L1".*?</div>`).FindString(out)
	}
	a := assert.New(t)

	check := item(IndicatorCheck)
	a.Contains(check, `data-slot="combobox-item-indicator"`)
	a.NotContains(check, `combobox-item-checkbox`)
	a.Contains(check, "pr-8")
	a.Less(strings.Index(check, `combobox-item-text`), strings.Index(check, `combobox-item-indicator`), "the check follows the label")

	box := item(IndicatorCheckbox)
	a.Contains(box, `<span aria-hidden="true" class="`+ItemCheckboxClass+`" data-slot="combobox-item-checkbox">`)
	a.NotContains(box, `combobox-item-indicator`)
	a.Contains(box, `class="`+ItemCheckIconClass+`"`, "the check is hidden by visibility, which forced colors keeps")
	a.NotContains(ItemCheckboxClass, "text-transparent")
	a.Contains(box, "pl-8")
	a.NotContains(box, "pr-8")
	a.Less(strings.Index(box, `combobox-item-checkbox`), strings.Index(box, `combobox-item-text`), "the checkbox comes before the label")
	a.Contains(box, `role="option" aria-selected="true"`)
}

func TestGroup(t *testing.T) {
	out := render(t, with(Root(RootProps{ID: "c", Label: "Label"}),
		with(List(ListProps{}),
			with(Group(GroupProps{Label: "Housecat", Value: "housecat"}), Item(ItemProps{Group: "housecat", Label: "🐈 Clients", Value: "L1"})),
			with(Group(GroupProps{Label: "Other", Value: "other"})),
		),
	))
	a := assert.New(t)
	a.Contains(out, `<div role="group" aria-labelledby="c-group-housecat-label" class="`+strings.ReplaceAll(GroupClass, "&", "&amp;")+`" data-slot="combobox-group" data-group="housecat">`)
	a.Contains(out, `<div id="c-group-housecat-label" class="`+GroupLabelClass+`" data-slot="combobox-group-label">Housecat</div>`)
	a.Contains(out, `data-label="🐈 Clients" data-group="housecat"`)
	a.Contains(out, `data-group="other">`, "an empty group is still rendered, for insertItem")
	a.Less(strings.Index(out, `combobox-group-label">Housecat`), strings.Index(out, `c-item-L1`), "the heading comes before the options")
	a.Contains(GroupClass, ":hidden", "a group with no option showing hides itself")

	alone := render(t, Item(ItemProps{Label: "Clients", Value: "L1"}))
	a.NotContains(alone, "data-group", "an option outside any group carries no group")
}

// TestTriggerAttributesKeepTheirField covers a caller that reads the
// trigger's attributes more than once inside one field: each read is wired to
// the field's label, help and error, and a second control in the field is not.
func TestTriggerAttributesKeepTheirField(t *testing.T) {
	f := &control.Field{DescribedBy: "f-help", ID: "f", Invalid: true, LabelID: "f-label"}
	var reads []templ.Attributes
	read := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		reads = append(reads, TriggerAttributes(ctx))
		return nil
	})
	other := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		assert.Nil(t, control.Claim(ctx))
		return nil
	})
	ctx := control.With(context.Background(), f)
	require.NoError(t, with(Root(RootProps{ID: "cb", Items: labels, Label: "Labels"}), read, read, other).Render(ctx, io.Discard))
	require.Len(t, reads, 2)
	for _, attrs := range reads {
		assert.Equal(t, "f-label", attrs["aria-labelledby"])
		assert.Equal(t, "f-help", attrs["aria-describedby"])
		assert.Equal(t, "true", attrs["aria-invalid"])
		assert.Nil(t, attrs["aria-label"])
	}
	assert.Equal(t, reads[0]["id"], reads[1]["id"])
}

func TestRootAnchor(t *testing.T) {
	a := assert.New(t)
	a.Contains(render(t, fixture(RootProps{Anchor: "more-trigger", ID: "s", Label: "Label as"}, TriggerIcon(button.IconProps{Icon: icons.Label, Size: button.IconSizeMd}))), `data-slot="combobox" data-anchor="more-trigger"`)
	a.NotContains(render(t, fixture(RootProps{ID: "s", Label: "Label as"}, TriggerIcon(button.IconProps{Icon: icons.Label, Size: button.IconSizeMd}))), `data-anchor`)
}

func TestGridAndRemoteAreOptIn(t *testing.T) {
	a := assert.New(t)
	plain := render(t, fixture(RootProps{ID: "g", Label: "Icon"}, Trigger(TriggerProps{})))
	a.NotContains(plain, "data-grid")
	a.NotContains(plain, "data-remote")

	both := render(t, fixture(RootProps{Grid: true, ID: "g", Label: "Icon", Remote: true}, Trigger(TriggerProps{})))
	a.Regexp(`<div[^>]*data-slot="combobox"[^>]*data-grid[ >]`, both)
	a.Regexp(`<div[^>]*data-slot="combobox"[^>]*data-remote[ >]`, both)
}

func TestInputLabel(t *testing.T) {
	a := assert.New(t)
	root := RootProps{ID: "c", Label: "Choose icon"}
	a.Contains(render(t, with(Root(root), Input(InputProps{}))), `id="c-input" role="combobox" aria-autocomplete="list" aria-controls="c-list" aria-expanded="true" aria-label="Choose icon"`)
	a.Contains(render(t, with(Root(root), Input(InputProps{Label: "Search icons"}))), `aria-expanded="true" aria-label="Search icons"`)
}

// TestScopeGivesAServerRenderedItemItsRoot covers the options a server renders
// on their own: they take their ids and selected state from the Root they are
// inserted into, and Scope draws no box of its own.
func TestScopeGivesAServerRenderedItemItsRoot(t *testing.T) {
	a := assert.New(t)
	props := RootProps{ID: "g", Label: "Icon", Value: []string{"L2", "L3"}}
	out := render(t, with(Scope(props), Item(ItemProps{Label: "Clients", Value: "L1"}), Item(ItemProps{Label: "Receipts", Value: "L2"}), Item(ItemProps{Label: "Travel", Value: "L3"})))
	a.NotContains(out, `data-slot="combobox"`)
	a.Contains(out, `id="g-item-L1" role="option" aria-selected="false"`)
	a.Contains(out, `id="g-item-L2" role="option" aria-selected="true"`)
	a.Contains(out, `id="g-item-L3" role="option" aria-selected="false"`, "a single combobox keeps only the first value")

	props.Multiple = true
	multiple := render(t, with(Scope(props), Item(ItemProps{Label: "Travel", Value: "L3"})))
	a.Contains(multiple, `id="g-item-L3" role="option" aria-selected="true"`)
}

func TestItemRing(t *testing.T) {
	a := assert.New(t)
	root := RootProps{ID: "g", Label: "Icon", Value: []string{"mail"}}
	out := render(t, with(Root(root), with(Item(ItemProps{Indicator: IndicatorRing, Label: "Mail", Value: "mail"}), text("<svg></svg>"))))
	item := regexp.MustCompile(`(?s)<div id="g-item-mail".*?</div>`).FindString(out)
	a.Contains(item, `aria-label="Mail"`, "the label names a tile that draws a glyph")
	a.Contains(item, "justify-center")
	a.Contains(item, "data-[selected]:ring-2")
	a.Contains(item, "<svg></svg>", "the children are drawn")
	a.NotContains(item, "combobox-item-text")
	a.NotContains(item, "combobox-item-indicator")
	a.NotContains(item, "combobox-item-checkbox")

	check := render(t, with(Root(root), Item(ItemProps{Label: "Mail", Value: "mail"})))
	a.NotContains(check, `aria-label="Mail"`)
	a.NotContains(check, "ring-2")
}

func TestFieldTriggerDrawsItsChildren(t *testing.T) {
	a := assert.New(t)
	out := render(t, with(Root(RootProps{ID: "g", Label: "Icon"}), with(FieldTrigger(TriggerFieldProps{Class: "w-16"}), text("<svg></svg>"))))
	trigger := regexp.MustCompile(`(?s)<button[^>]*id="g-trigger".*?</button>`).FindString(out)
	a.Contains(trigger, "<svg></svg>")
	a.Contains(trigger, "w-16")
	a.NotContains(trigger, `data-slot="combobox-value"`)
	a.Less(strings.Index(trigger, "<svg></svg>"), strings.Index(trigger, `aria-hidden="true"`), "the chevron follows the children")
}

func TestRequiredComboboxDisabledTrigger(t *testing.T) {
	for _, tt := range []struct {
		_name   string
		trigger templ.Component
	}{
		{"field", TriggerField(TriggerFieldProps{Attributes: templ.Attributes{"disabled": true}})},
		{"icon", TriggerIcon(button.IconProps{Disabled: true, Icon: icons.Label, Size: button.IconSizeMd})},
	} {
		t.Run(tt._name, func(t *testing.T) {
			html := render(t, fixture(RootProps{ID: "disabled", Items: labels, Label: "Choice", Name: "choice", Required: true}, tt.trigger))
			require.Regexp(t, `<textarea[^>]*required disabled`, html)
			require.Regexp(t, `<input type="hidden"[^>]*disabled`, html)
			require.Contains(t, html, `form="" data-slot="combobox-input"`)
		})
	}
}
