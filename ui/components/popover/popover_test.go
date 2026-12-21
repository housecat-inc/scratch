package popover

import (
	"bytes"
	"context"
	"io"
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

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(context.Background(), &buf))
	return buf.String()
}

func inRoot(props RootProps, parts ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, part := range parts {
				if err := part.Render(ctx, w); err != nil {
					return err
				}
			}
			return nil
		})
		return Root(props).Render(templ.WithChildren(ctx, body), w)
	})
}

func withChild(c templ.Component, child templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, child), w)
	})
}

func TestPopover(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name: "wires trigger, positioner, popup, title, description and close by one id",
			in: inRoot(RootProps{ID: "p1"},
				withChild(Trigger(TriggerProps{}), text("Open")),
				withChild(Positioner(PositionerProps{}), withChild(Popup(PopupProps{}),
					templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
						for _, part := range []templ.Component{
							withChild(Title(TitleProps{}), text("Details")),
							withChild(Description(DescriptionProps{}), text("More")),
							withChild(Close(CloseProps{}), text("Close")),
						} {
							if err := part.Render(ctx, w); err != nil {
								return err
							}
						}
						return nil
					}),
				)),
			),
			contains: []string{
				`data-slot="popover"`,
				`class="contents"`,
				`<button type="button" popovertarget="p1" aria-haspopup="dialog" aria-expanded="false"`,
				`data-slot="popover-trigger"`,
				`popover="auto" id="p1"`,
				`data-slot="popover-positioner"`,
				`data-side="bottom"`,
				`data-align="center"`,
				`open:opacity-100`,
				`open:transition-[opacity,display]`,
				`starting:open:opacity-0`,
				`transition-discrete`,
				`role="dialog" tabindex="-1"`,
				`data-slot="popover-popup"`,
				`data-slot="popover-arrow"`,
				`aria-hidden="true"`,
				`<h2 id="p1-title"`,
				`data-slot="popover-title"`,
				`<p id="p1-description"`,
				`data-slot="popover-description"`,
				`popovertarget="p1" popovertargetaction="hide"`,
				`data-slot="popover-close"`,
			},
			notIn: []string{`data-default-open`, `data-modal`, `data-open-on-hover`, `data-delay`},
		},
		{
			_name: "marks root and trigger options for the script",
			in: inRoot(RootProps{DefaultOpen: true, ID: "p2", Modal: true},
				withChild(Trigger(TriggerProps{CloseDelay: 200, Delay: 500, OpenOnHover: true}), text("Open")),
				withChild(Positioner(PositionerProps{Align: AlignEnd, AlignOffset: 4, ArrowPadding: 8, CollisionPadding: 12, Side: SideTop, SideOffset: 6}), text("")),
			),
			contains: []string{
				`data-default-open`,
				`data-modal`,
				`data-open-on-hover`,
				`data-delay="500"`,
				`data-close-delay="200"`,
				`data-side="top"`,
				`data-align="end"`,
				`data-align-offset="4"`,
				`data-arrow-padding="8"`,
				`data-collision-padding="12"`,
				`data-side-offset="6"`,
			},
		},
		{
			_name: "gives the arrow the side the positioner asked for",
			in: inRoot(RootProps{ID: "p3"},
				withChild(Positioner(PositionerProps{Side: SideLeft}), withChild(Popup(PopupProps{}), text(""))),
			),
			contains: []string{`data-slot="popover-arrow" data-side="left"`},
		},
		{
			_name:    "a dialog popup brings its own arrow",
			in:       withChild(Popup(PopupProps{}), text("Details")),
			contains: []string{`data-slot="popover-arrow"`, `bg-popover`},
		},
		{
			_name:    "a hint popup has no arrow",
			in:       withChild(Popup(PopupProps{Variant: VariantHint}), text("Hint")),
			contains: []string{`bg-tooltip`, `text-tooltip-foreground`, `type-body-100`},
			notIn:    []string{`data-slot="popover-arrow"`},
		},
		{
			_name:    "Text names its trigger and positioner by the id it is given",
			in:       withChild(Text(TextProps{ID: "more", Text: "Hidden"}), text("+2")),
			contains: []string{`popovertarget="more"`, `popover="auto" id="more"`},
		},
		{
			_name:    "makes an id up when none is given",
			in:       inRoot(RootProps{}, withChild(Trigger(TriggerProps{}), text("Open"))),
			contains: []string{`popovertarget="id-`},
		},
		{
			// On the hint, where no arrow comes along to paint bg-popover of its
			// own, so the fill left standing is the one the class asked for.
			_name:    "lets the popup class override the paint its variant brings",
			in:       withChild(Popup(PopupProps{Attributes: templ.Attributes{"data-variant": "filled"}, Class: "bg-destructive", Variant: VariantHint}), text("Hint")),
			contains: []string{`data-variant="filled"`, `bg-destructive`, `shadow-lg`},
			notIn:    []string{`bg-popover`, `bg-tooltip`},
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

func TestTriggerAttributes(t *testing.T) {
	a := assert.New(t)
	ctx := context.WithValue(context.Background(), idKey, "p9")
	a.Equal(templ.Attributes{
		"aria-expanded": "false",
		"aria-haspopup": "dialog",
		"popovertarget": "p9",
	}, TriggerAttributes(ctx))
}
