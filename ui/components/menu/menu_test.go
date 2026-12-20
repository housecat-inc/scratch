package menu

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/button"
)

func text(s string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(context.Background(), &buf))
	return buf.String()
}

func parts(parts ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, part := range parts {
			if err := part.Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

func withChild(c templ.Component, children ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, parts(children...)), w)
	})
}

// inMenu renders items inside a whole menu, so the parts that read the root's
// id from the context find one.
func inMenu(id string, items ...templ.Component) templ.Component {
	return withChild(Root(RootProps{ID: id}),
		withChild(Trigger(TriggerProps{}), text("Open")),
		withChild(Positioner(PositionerProps{}), withChild(Popup(PopupProps{}), items...)),
	)
}

func TestMenu(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name: "wires the trigger to the positioner and popup by the root's id",
			in: inMenu("m1",
				withChild(Item(ItemProps{}), text("Rename")),
				withChild(LinkItem(LinkItemProps{Href: "/settings"}), text("Settings")),
				Separator(SeparatorProps{}),
			),
			contains: []string{
				`<div class="contents" data-slot="menu">`,
				`<button type="button" class="cursor-pointer" aria-controls="m1-popup" aria-expanded="false" aria-haspopup="menu" data-slot="menu-trigger" id="m1-trigger" popovertarget="m1">`,
				`popover="auto" id="m1"`,
				`data-slot="menu-positioner" data-align="end" data-side="bottom"`,
				`open:opacity-100`,
				`<div id="m1-popup" role="menu" aria-labelledby="m1-trigger" tabindex="-1"`,
				`data-slot="menu-popup"`,
				`bg-popover`,
				`min-w-[var(--anchor-width)]`,
				`squircle-lg`,
				`squircle-sm`,
				`<button type="button" role="menuitem" tabindex="-1"`,
				`<a href="/settings" role="menuitem" tabindex="-1"`,
				`data-slot="menu-item"`,
				`max-docked:min-h-11`,
				`data-[highlighted]:bg-accent`,
				`<div role="separator"`,
				`data-slot="menu-separator"`,
			},
			notIn: []string{`data-disabled`, `aria-disabled`, ` form=`, ` target=`, `data-prevent-close`, `data-side-offset`, `data-align-offset`},
		},
		{
			_name: "a submit item names the form it posts, and a disabled one is marked for the script and its paint",
			in: inMenu("m2",
				withChild(Item(ItemProps{Form: "reset-form", Type: button.TypeSubmit}), text("Reset")),
				withChild(Item(ItemProps{Disabled: true}), text("Archive")),
			),
			contains: []string{
				`<button type="submit" role="menuitem" tabindex="-1" form="reset-form"`,
				`<button type="button" role="menuitem" tabindex="-1" disabled data-disabled`,
				`data-[disabled]:opacity-50`,
			},
		},
		{
			_name: "a radio item says which choice is in force and submits the form it names",
			in: inMenu("m12", withChild(Group(GroupProps{}),
				withChild(RadioItem(RadioItemProps{Attributes: templ.Attributes{"name": "account", "value": "work@example.com"}, Checked: true, Form: "pick"}), text("work@example.com")),
				withChild(RadioItem(RadioItemProps{Attributes: templ.Attributes{"name": "account", "value": "home@example.com"}}), text("home@example.com")),
			)),
			contains: []string{
				`<button type="submit" role="menuitemradio" aria-checked="true" tabindex="-1" form="pick" class=`,
				`<button type="submit" role="menuitemradio" aria-checked="false" tabindex="-1" class=`,
				`data-slot="menu-item"`,
				`name="account" value="work@example.com"`,
				`data-[highlighted]:bg-accent`,
			},
		},
		{
			_name: "a checkbox item says whether it is on, keeps the menu open, and draws its switch off aria-checked",
			in: inMenu("m14",
				withChild(CheckboxItem(CheckboxItemProps{Attributes: templ.Attributes{"data-action": "readout"}}), text("Readout")),
				withChild(CheckboxItem(CheckboxItemProps{Checked: true}), text("Grid")),
			),
			contains: []string{
				`<button type="button" role="menuitemcheckbox" aria-checked="false" tabindex="-1" data-prevent-close class=`,
				`<button type="button" role="menuitemcheckbox" aria-checked="true" tabindex="-1" data-prevent-close class=`,
				`data-slot="menu-item" data-action="readout">Readout<span aria-hidden="true" data-slot="menu-item-switch"`,
				`group-aria-checked/menu-item:bg-primary`,
				`group-aria-checked/menu-item:translate-x-3.5`,
				`data-[highlighted]:bg-accent`,
			},
			notIn: []string{`<input`, ` form=`},
		},
		{
			_name: "an icon trigger is the kit's icon button wired as the trigger, named by its label, with the root's id and no link",
			in: withChild(Root(RootProps{ID: "m13"}),
				TriggerIcon(button.IconProps{Attributes: templ.Attributes{"aria-label": "More actions"}, Href: "/elsewhere", ID: "mine", Icon: "more", Size: button.IconSizeMd}),
				withChild(Positioner(PositionerProps{}), withChild(Popup(PopupProps{}), withChild(Item(ItemProps{}), text("Archive")))),
			),
			contains: []string{
				`id="m13-trigger"`,
				`popovertarget="m13"`,
				`aria-haspopup="menu"`,
				`aria-expanded="false"`,
				`aria-controls="m13-popup"`,
				`data-slot="menu-trigger"`,
				`aria-label="More actions"`,
				`<div id="m13-popup" role="menu" aria-labelledby="m13-trigger"`,
			},
			notIn: []string{`data-slot="button-icon"`, `id="mine"`, `href=`, `<a `},
		},
		{
			_name: "a disabled link item has no href to follow",
			in:    inMenu("m3", withChild(LinkItem(LinkItemProps{Disabled: true, Href: "/settings"}), text("Settings"))),
			contains: []string{
				`<a role="menuitem" tabindex="-1" aria-disabled="true" data-disabled`,
			},
			notIn: []string{`href=`},
		},
		{
			_name: "a link item passes its target, and either item can stay open when chosen",
			in: inMenu("m4",
				withChild(LinkItem(LinkItemProps{Href: "https://example.com", PreventClose: true, Target: "_blank"}), text("Docs")),
				withChild(Item(ItemProps{PreventClose: true}), text("Refresh")),
			),
			contains: []string{
				`<a href="https://example.com" target="_blank" role="menuitem" tabindex="-1" data-prevent-close`,
				`<button type="button" role="menuitem" tabindex="-1" data-prevent-close`,
			},
		},
		{
			_name: "a group is labelled by its label, with ids made from the root's",
			in: inMenu("m5",
				withChild(Group(GroupProps{}), withChild(GroupLabel(GroupLabelProps{}), text("Account")), withChild(Item(ItemProps{}), text("Profile"))),
				withChild(Group(GroupProps{}), withChild(GroupLabel(GroupLabelProps{}), text("Help")), withChild(Item(ItemProps{}), text("Docs"))),
			),
			contains: []string{
				`<div role="group" aria-labelledby="m5-group-1-label"`,
				`<div id="m5-group-1-label"`,
				`<div role="group" aria-labelledby="m5-group-2-label"`,
				`<div id="m5-group-2-label"`,
				`data-slot="menu-group"`,
				`data-slot="menu-group-label"`,
			},
		},
		{
			_name:    "a group given an id labels by it",
			in:       inMenu("m6", withChild(Group(GroupProps{ID: "account"}), withChild(GroupLabel(GroupLabelProps{}), text("Account")))),
			contains: []string{`<div role="group" aria-labelledby="account-label"`, `<div id="account-label"`},
		},
		{
			_name:    "a group without a label names none",
			in:       withChild(Root(RootProps{ID: "m7"}), withChild(Group(GroupProps{}), withChild(Item(ItemProps{}), text("Profile")))),
			contains: []string{`<div role="group" class="group/menu-group" data-slot="menu-group">`},
			notIn:    []string{`aria-labelledby`},
		},
		{
			_name: "a group whose items do not all carry a glyph keeps their labels in one column",
			in: withChild(Root(RootProps{ID: "m11"}), withChild(Group(GroupProps{}),
				withChild(LinkItem(LinkItemProps{Href: "/settings"}), withChild(ItemIcon(ItemIconProps{}), text("*")), text("Settings")),
				withChild(Item(ItemProps{}), text("Sign out")),
			)),
			contains: []string{
				`class="group/menu-group"`,
				`data-slot="menu-item-icon" aria-hidden="true"`,
				`size-4`,
				`group/menu-item`,
				`group-data-[highlighted]/menu-item:text-accent-foreground`,
				`group-has-[[data-slot=menu-item-icon]]/menu-group:not-has-[[data-slot=menu-item-icon]]:ps-8`,
			},
		},
		{
			_name: "marks the positioner's placement for the script",
			in: withChild(Root(RootProps{ID: "m8"}),
				withChild(Positioner(PositionerProps{Align: AlignStart, AlignOffset: 2, Side: SideTop, SideOffset: 6}), text("")),
			),
			contains: []string{`data-align="start"`, `data-side="top"`, `data-side-offset="6"`, `data-align-offset="2"`},
		},
		{
			_name:    "a shortcut sits at the end of its item",
			in:       inMenu("m9", withChild(Item(ItemProps{}), text("Search"), withChild(Shortcut(ShortcutProps{}), text("⌘K")))),
			contains: []string{`data-slot="menu-shortcut"`, `ms-auto`, `>⌘K</span>`},
		},
		{
			_name:    "makes an id up when none is given",
			in:       withChild(Root(RootProps{}), withChild(Trigger(TriggerProps{}), text("Open"))),
			contains: []string{`popovertarget="id-`},
		},
		{
			_name: "lays each part's class and attributes over its own",
			in: withChild(Root(RootProps{Attributes: templ.Attributes{"data-name": "account"}, Class: "block", ID: "m10"}),
				withChild(Trigger(TriggerProps{Attributes: templ.Attributes{"data-tour-anchor": "account"}, Class: "w-full"}), text("Open")),
				withChild(Positioner(PositionerProps{Class: "duration-75"}), withChild(Popup(PopupProps{Class: "min-w-56"}),
					withChild(Item(ItemProps{Attributes: templ.Attributes{"data-action": "reset"}, Class: "text-destructive"}), text("Reset")),
				)),
			),
			contains: []string{
				`data-name="account"`,
				`class="block"`,
				`data-tour-anchor="account"`,
				`w-full`,
				`duration-75`,
				`min-w-56`,
				`data-action="reset"`,
				`text-destructive`,
			},
			notIn: []string{`duration-150`, `min-w-[var(--anchor-width)]`},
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

// TestTriggerAttributesMatchTrigger checks a button drawn elsewhere and given
// TriggerAttributes is wired to the menu the way Trigger's own button is.
func TestTriggerAttributesMatchTrigger(t *testing.T) {
	var got templ.Attributes
	capture := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		got = TriggerAttributes(ctx)
		return nil
	})
	out := render(t, withChild(Root(RootProps{ID: "m1"}), capture, withChild(Trigger(TriggerProps{}), text("Open"))))

	a := assert.New(t)
	a.Len(got, 6)
	for name, value := range got {
		a.Contains(out, name+`="`+value.(string)+`"`)
	}
}

// TestTriggerIDIsTheTriggersID holds TriggerID to the id TriggerAttributes
// gives the trigger, which a control anchoring to the trigger relies on.
func TestTriggerIDIsTheTriggersID(t *testing.T) {
	tests := []struct {
		_name string
		in    string
	}{
		{_name: "a named root", in: "m1"},
		{_name: "the reader's More menu", in: "gm-reader-more"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var got templ.Attributes
			capture := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				got = TriggerAttributes(ctx)
				return nil
			})
			render(t, withChild(Root(RootProps{ID: tt.in}), capture))
			assert.Equal(t, got["id"], TriggerID(tt.in))
		})
	}
}

// TestOpenerAttributesNameTheMenu holds an opener to the ids its menu's
// parts wear: the popup it controls and the positioner menu.ts finds by it.
func TestOpenerAttributesNameTheMenu(t *testing.T) {
	a := assert.New(t)
	out := render(t, inMenu("m1", withChild(Item(ItemProps{}), text("Rename"))))
	got := OpenerAttributes("m1")
	a.Equal(templ.Attributes{"aria-controls": "m1-popup", "aria-expanded": "false", "aria-haspopup": "menu", "data-menu-opener": "m1"}, got)
	a.Contains(out, `<div id="`+got["aria-controls"].(string)+`" role="menu"`)
	a.Contains(out, `popover="auto" id="`+got["data-menu-opener"].(string)+`"`)
}
