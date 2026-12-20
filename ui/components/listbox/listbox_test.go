package listbox

import (
	"bytes"
	"context"
	"io"
	"regexp"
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

func render(t *testing.T, c templ.Component, children ...templ.Component) string {
	t.Helper()
	ctx := context.Background()
	if len(children) > 0 {
		ctx = templ.WithChildren(ctx, children[0])
	}
	var buf bytes.Buffer
	require.NoError(t, c.Render(ctx, &buf))
	return buf.String()
}

func TestPositioner(t *testing.T) {
	const base = "fixed inset-auto m-0 w-max overflow-visible border-0 bg-transparent p-0 opacity-0 transition-[opacity,display,overlay] transition-discrete duration-100 open:opacity-100 open:transition-[opacity,display] starting:open:opacity-0"
	classAttr := regexp.MustCompile(`class="([^"]*)"`)
	tests := []struct {
		_name string
		in    PositionerProps
		out   string
	}{
		{
			_name: "a top-layer popover named and hooked by its caller",
			in:    PositionerProps{Align: AlignEnd, ID: "m-positioner", Side: SideTop, SideOffset: 6, Slot: "selectbox-positioner"},
			out:   `<div popover="auto" id="m-positioner" class="…" data-slot="selectbox-positioner" data-align="end" data-side="top" data-side-offset="6">list</div>`,
		},
		{
			_name: "unset align and side are spelled out and a zero offset is left off",
			in:    PositionerProps{ID: "p", Slot: "combobox-positioner"},
			out:   `<div popover="auto" id="p" class="…" data-slot="combobox-positioner" data-align="start" data-side="bottom">list</div>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := render(t, Positioner(tt.in), text("list"))
			assert.Equal(t, tt.out, classAttr.ReplaceAllString(got, `class="…"`))
			assert.ElementsMatch(t, strings.Fields(base), strings.Fields(classAttr.FindStringSubmatch(got)[1]))
		})
	}
	t.Run("a caller's class and attributes are added", func(t *testing.T) {
		got := render(t, Positioner(PositionerProps{Class: "z-50", Attributes: templ.Attributes{"data-x": "y"}, ID: "p", Slot: "s"}), text("list"))
		assert.Contains(t, strings.Fields(classAttr.FindStringSubmatch(got)[1]), "z-50")
		assert.Contains(t, got, `data-x="y"`)
	})
}

func TestItemIndicator(t *testing.T) {
	out := render(t, ItemIndicator(ItemIndicatorProps{Slot: "selectbox-item-indicator"}))
	a := assert.New(t)
	a.Contains(out, `<span aria-hidden="true" class="invisible absolute top-2 right-2 group-data-[selected]/listbox-item:visible" data-slot="selectbox-item-indicator">`)
	a.Contains(out, `<svg`)
}

func TestFieldTriggerClass(t *testing.T) {
	tests := []struct {
		_name string
		in    FieldSize
		look  FieldLook
		out   []string
		notIn []string
	}{
		{_name: "a box is a form field, in the inputs' box", in: FieldSizeSm, out: []string{"h-8", "gap-1", "pr-2", "ps-(--listbox-trigger-inset)", "[--listbox-trigger-inset:calc(var(--spacing)*3)]", "group/listbox-trigger", "border", "border-input", "bg-background", "squircle-lg", "data-[popup-open]:border-ring"}, notIn: []string{"rounded-full", "bg-muted"}},
		{_name: "a pill is a toolbar's, whatever its size", in: FieldSizeSm, look: FieldLookPill, out: []string{"h-8", "squircle-pill", "bg-muted", "data-[popup-open]:bg-accent"}, notIn: []string{"border-input"}},
		{_name: "Xs is shorter", in: FieldSizeXs, look: FieldLookPill, out: []string{"h-6", "gap-0.5", "pr-1.5", "ps-(--listbox-trigger-inset)", "[--listbox-trigger-inset:calc(var(--spacing)*2)]", "group/listbox-trigger"}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := strings.Fields(FieldTriggerClass(tt.in, tt.look, ""))
			for _, want := range tt.out {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
	t.Run("a caller class merges over the base", func(t *testing.T) {
		assert.Contains(t, strings.Fields(FieldTriggerClass(FieldSizeSm, FieldLookBox, "bg-muted")), "bg-muted")
		assert.NotContains(t, strings.Fields(FieldTriggerClass(FieldSizeSm, FieldLookBox, "bg-muted")), "bg-background")
	})
	t.Run("a box's chevron stays muted and a pill's lights up", func(t *testing.T) {
		assert.NotContains(t, FieldChevronClass(FieldLookBox), "accent")
		assert.Contains(t, FieldChevronClass(FieldLookPill), "group-hover/listbox-trigger:text-accent-foreground")
	})
}

func TestNames(t *testing.T) {
	a := assert.New(t)
	a.Equal("start", AlignStart.Name())
	a.Equal("end", AlignEnd.Name())
	a.Equal("bottom", SideBottom.Name())
	a.Equal("top", SideTop.Name())
	a.Equal("sm", FieldSizeSm.Name())
	a.Equal("xs", FieldSizeXs.Name())
	a.Equal(14, FieldSizeSm.Chevron())
	a.Equal(12, FieldSizeXs.Chevron())
}

func TestClassStrings(t *testing.T) {
	a := assert.New(t)
	a.Contains(ItemClass, "group/listbox-item")
	a.Contains(ItemClass, "data-[highlighted]:bg-accent")
	a.NotContains(ItemClass, "data-[active]")
	a.Contains(ItemDescriptionClass, "group-data-[highlighted]/listbox-item:text-accent-foreground")
	a.Contains(PopupClass, "min-w-[var(--anchor-width)]")
	a.Equal("-ms-(--listbox-trigger-inset)", FieldTriggerTextStart)
}

func TestPopupClassIsSurfaceAndScroll(t *testing.T) {
	want := append(append([]string{"min-w-[var(--anchor-width)]"}, strings.Fields(PopupSurfaceClass)...), strings.Fields(PopupScrollClass)...)
	assert.ElementsMatch(t, want, strings.Fields(PopupClass))
}
