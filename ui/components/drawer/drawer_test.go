package drawer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// classTokensFor extracts the space-separated class tokens of the element
// carrying the given data-slot value. Use this instead of an exact-string or
// substring assertion against a TwMerge'd class attribute: the vendored
// tailwind-merge-go builds its output by joining from a Go map, so a merged
// string's token ORDER is not guaranteed stable across process runs, even
// though the token set is. Comparing tokens, not string layout, is what
// would have caught a concatenation bug like a missing separating space
// between two classes.
func classTokensFor(t *testing.T, html, dataSlot string) []string {
	t.Helper()
	re := regexp.MustCompile(`class="([^"]*)"[^>]*data-slot="` + regexp.QuoteMeta(dataSlot) + `"`)
	m := re.FindStringSubmatch(html)
	require.NotNil(t, m, "no element with data-slot=%q found in: %s", dataSlot, html)
	return strings.Fields(m[1])
}

func TestDrawer(t *testing.T) {
	tests := []struct {
		_name                string
		in                   Props
		contains             []string
		notIn                []string
		asideTokensContain   []string
		asideTokensNotIn     []string
		clipTokensContain    []string
		clipTokensNotIn      []string
		contentTokensContain []string
		contentTokensNotIn   []string
	}{
		{
			_name: "a right drawer that collapses out of sight is an in-flow panel above docked, collapsed to nothing, and an off-screen overlay below it",
			in:    Props{CollapsedWidth: CollapsedHidden, Docked: DockedCollapsed, ID: "mail-chat-rail", Label: "Chat", Side: SideRight, Width: "400px"},
			contains: []string{
				`id="mail-chat-rail"`,
				`data-slot="drawer"`,
				`data-side="right"`,
				`aria-label="Chat"`,
				`data-collapse="hidden"`,
				`data-docked="collapsed"`,
				"fixed",
				"right-0",
				"max-docked:w-[var(--drawer-width)]",
				"max-docked:translate-x-full",
				"transition-none", "max-docked:transition-[translate]", "docked:transition-[width,margin,box-shadow]",
				"duration-150",
				"data-resizing:transition-none",
				"data-[drawer-open]:max-docked:translate-x-0",
				"--drawer-width:400px",
				"--drawer-collapsed-width:0px",
			},
			asideTokensContain: []string{
				"docked:relative",
				"docked:shrink-0",
				"docked:w-[var(--drawer-width)]",
				"data-[docked=collapsed]:docked:w-[var(--drawer-collapsed-width)]",
				"data-[docked=peek]:docked:ml-[calc(var(--drawer-collapsed-width)_-_var(--drawer-width))]",
				"data-[docked=peek]:docked:z-[70]",
				"motion-reduce:docked:transition-none",
				"docked:border-l",
				"data-[docked=collapsed]:docked:border-0",
			},
			notIn:            []string{"data-drawer-open", "docked:mr-"},
			asideTokensNotIn: []string{"docked:border-r", "docked:static", "docked:w-0", "data-[docked=collapsed]:docked:z-[70]", "docked:duration-(--shell-sidebar-duration)"},
			clipTokensContain: []string{
				"docked:visible",
				"docked:group-data-[docked=collapsed]/drawer:invisible",
				"docked:group-data-[docked=collapsed]/drawer:duration-150",
			},
		},
		{
			_name:    "a collapsed width of 0 collapses out of sight, as CollapsedHidden does",
			in:       Props{CollapsedWidth: "0", ID: "r", Label: "L", Side: SideRight},
			contains: []string{`data-collapse="hidden"`, `data-docked="expanded"`},
		},
		{
			_name:    "a zero collapsed width in any unit collapses out of sight",
			in:       Props{CollapsedWidth: "0rem", ID: "r", Label: "L", Side: SideRight},
			contains: []string{`data-collapse="hidden"`},
		},
		{
			_name:    "a collapsed width that only starts with a zero is a column",
			in:       Props{CollapsedWidth: "0.5rem", ID: "r", Label: "L", Side: SideRight},
			contains: []string{`data-collapse="column"`},
		},
		{
			_name: "a left drawer that collapses to a column keeps its contents, sits above the content while collapsed or peeking, and peeks over the content to its right with a shadow",
			in:    Props{CollapsedWidth: "var(--shell-sidebar-collapsed-width)", Docked: DockedPeek, ID: "nav", Label: "Navigation", Side: SideLeft, Width: "16rem"},
			contains: []string{
				`data-collapse="column"`,
				`data-docked="peek"`,
				"--drawer-collapsed-width:var(--shell-sidebar-collapsed-width)",
			},
			asideTokensContain: []string{
				"docked:border-r",
				"docked:transition-[width,margin,box-shadow]",
				"docked:duration-(--shell-sidebar-duration)",
				"data-[docked=collapsed]:docked:w-[var(--drawer-collapsed-width)]",
				"data-[docked=collapsed]:docked:z-[70]",
				"data-[docked=peek]:docked:z-[70]",
				"data-[docked=peek]:docked:mr-[calc(var(--drawer-collapsed-width)_-_var(--drawer-width))]",
				"data-[docked=peek]:docked:shadow-[0_8px_32px_rgb(0_0_0/0.18)]",
			},
			notIn:                []string{"data-[docked=collapsed]:docked:border-0", "docked:ml-", "docked:border-l"},
			clipTokensContain:    []string{"docked:visible"},
			clipTokensNotIn:      []string{"docked:group-data-[docked=collapsed]/drawer:invisible"},
			contentTokensContain: []string{"w-full"},
			contentTokensNotIn:   []string{"w-[var(--drawer-width)]"},
		},
		{
			_name: "a drawer with no collapsed width cannot collapse: it is expanded whatever Docked says, with no docked transition",
			in:    Props{Docked: DockedCollapsed, ID: "nav", Label: "Navigation", Side: SideLeft, Width: "16rem"},
			contains: []string{
				`data-collapse="none"`,
				`data-docked="expanded"`,
			},
			asideTokensContain: []string{
				"docked:relative",
				"docked:w-[var(--drawer-width)]",
				"docked:shrink-0",
				"docked:border-r",
			},
			notIn:                []string{"docked:transition-[width", "data-[docked=", "--drawer-collapsed-width"},
			asideTokensNotIn:     []string{"docked:static", "docked:translate-x-0"},
			clipTokensContain:    []string{"docked:visible"},
			contentTokensContain: []string{"w-full"},
			contentTokensNotIn:   []string{"w-[var(--drawer-width)]"},
		},
		{
			_name: "left drawer slides from the left below docked",
			in:    Props{ID: "nav", Label: "Navigation", Side: SideLeft, Width: "16rem"},
			contains: []string{
				`data-side="left"`,
				"left-0",
				"max-docked:-translate-x-full",
				"--drawer-width:16rem",
			},
			notIn: []string{"docked:border-l"},
		},
		{
			_name: "an open drawer is marked open, which moves it below docked and leaves its docked record alone",
			in:    Props{CollapsedWidth: CollapsedHidden, Docked: DockedCollapsed, ID: "nav", Label: "Navigation", Open: true, Side: SideRight, Width: "400px"},
			contains: []string{
				"data-drawer-open",
				`data-docked="collapsed"`,
				"data-[drawer-open]:max-docked:translate-x-0",
			},
		},
		{
			_name: "contents of a drawer that collapses out of sight keep the panel's full width so they do not rewrap as the panel collapses",
			in:    Props{CollapsedWidth: CollapsedHidden, ID: "nav", Label: "Navigation", Side: SideRight, Width: "400px"},
			contentTokensContain: []string{
				"flex", "h-full", "w-[var(--drawer-width)]", "flex-col",
				"max-docked:group-data-[compact=view]/drawer:w-full",
			},
			contentTokensNotIn: []string{"w-full"},
		},
		{
			_name: "a handle renders inside the aside, outside and ahead of the box that clips the contents, so it comes first in focus order",
			in:    Props{Handle: templ.Raw(`<button data-handle></button>`), ID: "nav", Label: "Navigation", Side: SideRight, Width: "400px"},
			contains: []string{
				`data-slot="drawer" style="--drawer-width:400px;"><button data-handle></button><div class="`,
			},
		},
		{
			_name: "the clip box shows instantly, with no transition delay, so drawer.ts can focus the first control on the same tick it opens",
			in:    Props{CollapsedWidth: CollapsedHidden, ID: "nav", Label: "Navigation", Side: SideRight, Width: "400px"},
			clipTokensContain: []string{
				"max-docked:group-data-[drawer-open]/drawer:duration-0",
				"docked:duration-0",
			},
		},
		{
			_name: "below docked the clip box is invisible unless the aside is open, taking a closed panel's contents out of the tab order from the same attribute a client toggle flips",
			in:    Props{ID: "nav", Label: "Navigation", Side: SideRight, Width: "400px"},
			contains: []string{
				"group/drawer",
				`data-slot="drawer-clip"`,
			},
			clipTokensContain: []string{
				"invisible", "h-full", "w-full", "overflow-hidden",
				"transition-[visibility]", "duration-150",
				"max-docked:group-data-[drawer-open]/drawer:visible",
			},
			clipTokensNotIn: []string{"group-data-[drawer-open]/drawer:visible"},
		},
		{
			_name: "backdrop is present and hidden once docked",
			in:    Props{ID: "nav", Label: "Navigation", Side: SideRight, Width: "400px"},
			contains: []string{
				"data-drawer-backdrop",
				"docked:hidden",
			},
		},
		{
			_name:    "caller class and attributes merge in",
			in:       Props{Attributes: templ.Attributes{"data-chat-rail": true}, Class: "bg-white", ID: "r", Label: "L", Side: SideRight, Width: "400px"},
			contains: []string{"data-chat-rail", "bg-white"},
		},
		{
			_name: "empty widths declare nothing, for a caller whose ancestor already declares them",
			in:    Props{ID: "r", Label: "L", Side: SideRight},
			notIn: []string{"style="},
		},
		{
			_name: "every dimension is a valued attribute, rendered with its default",
			in:    Props{ID: "nav", Label: "Navigation", Side: SideRight},
			contains: []string{
				`data-collapse="none"`,
				`data-control="caller"`,
				`data-docked="expanded"`,
				`data-compact="modal"`,
				`data-drawer-backdrop data-drawer-for="nav"`,
			},
		},
		{
			_name: "a modal compact drawer is drawer-width wide below docked and carries no safe-area padding of its own",
			in:    Props{ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{
				"max-docked:w-[var(--drawer-width)]",
			},
			notIn: []string{
				"max-docked:pt-[env(safe-area-inset-top)]",
				"max-docked:pb-[env(safe-area-inset-bottom)]",
				"max-docked:pl-[env(safe-area-inset-left)]",
				"max-docked:pr-[env(safe-area-inset-right)]",
				"data-[drawer-open]:max-docked:shadow-xl",
			},
		},
		{
			_name: "a view compact drawer fills its positioned ancestor and has no backdrop",
			in:    Props{Compact: CompactView, ID: "chat", Label: "Chat", Side: SideRight},
			contains: []string{
				`data-compact="view"`,
				"max-docked:absolute",
				"max-docked:inset-0",
				"max-docked:w-full",
				"max-docked:z-auto",
			},
			notIn: []string{"data-drawer-backdrop", "max-docked:w-[var(--drawer-width)]", "max-docked:pt-[env(safe-area-inset-top)]"},
		},
		{
			_name: "a bottom sheet slides up from the foot below docked, full width and rounded at the top, and stays a left column from docked up",
			in:    Props{CollapsedWidth: "3.5rem", CompactSide: SideBottom, Control: ControlSelf, ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{
				`data-compact-side="bottom"`,
				`data-side="left"`,
				"max-docked:inset-x-0",
				"max-docked:top-auto",
				"max-docked:bottom-0",
				"max-docked:h-[85%]",
				"max-docked:w-full",
				"max-docked:rounded-t-2xl",
				"max-docked:translate-y-full",
				"data-[drawer-open]:max-docked:translate-y-0",
				"max-docked:duration-(--drawer-duration)",
				"max-docked:ease-(--drawer-ease)",
				"data-[drawer-dragging]:transition-none",
				"motion-reduce:max-docked:transition-none",
				"max-docked:touch-pan-down",
				`aria-hidden="true"`,
				`data-slot="drawer-grabber"`,
			},
			asideTokensContain: []string{
				"docked:relative",
				"docked:border-r",
			},
			notIn:                []string{"max-docked:-translate-x-full", "max-docked:w-[var(--drawer-width)]", "tabindex", "role="},
			clipTokensContain:    []string{"max-docked:duration-(--drawer-duration)"},
			contentTokensContain: []string{"max-docked:group-data-[compact-side=bottom]/drawer:w-full"},
		},
		{
			_name:    "a side drawer comes in from its side and has no grabber",
			in:       Props{ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{`data-compact-side="left"`},
			notIn:    []string{"drawer-grabber", "max-docked:translate-y-full"},
		},
		{
			_name:    "a view drawer has no bottom sheet, whatever CompactSide says",
			in:       Props{Compact: CompactView, CompactSide: SideBottom, ID: "chat", Label: "Chat", Side: SideRight},
			contains: []string{`data-compact-side="right"`},
			notIn:    []string{"drawer-grabber", "max-docked:translate-y-full"},
		},
		{
			_name:    "a caller-controlled drawer has no bottom sheet, since nothing would drag it",
			in:       Props{CompactSide: SideBottom, ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{`data-compact-side="left"`, "max-docked:-translate-x-full"},
			notIn:    []string{"drawer-grabber", "max-docked:translate-y-full"},
		},
		{
			_name:    "a compact side other than bottom is the drawer's own side",
			in:       Props{CompactSide: SideRight, Control: ControlSelf, ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{`data-compact-side="left"`, "max-docked:-translate-x-full"},
			notIn:    []string{`data-compact-side="right"`, "drawer-grabber"},
		},
		{
			_name:    "a self-controlled drawer says so",
			in:       Props{Control: ControlSelf, ID: "nav", Label: "Navigation", Side: SideLeft},
			contains: []string{`data-control="self"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, "<p>contents</p>")
				return err
			})
			var buf bytes.Buffer
			r.NoError(Drawer(tt.in).Render(templ.WithChildren(context.Background(), body), &buf))
			out := buf.String()
			a.Contains(out, "<p>contents</p>")
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
			if len(tt.asideTokensContain) > 0 || len(tt.asideTokensNotIn) > 0 {
				tokens := classTokensFor(t, out, "drawer")
				for _, want := range tt.asideTokensContain {
					a.Contains(tokens, want)
				}
				for _, not := range tt.asideTokensNotIn {
					a.NotContains(tokens, not)
				}
			}
			if len(tt.clipTokensContain) > 0 || len(tt.clipTokensNotIn) > 0 {
				tokens := classTokensFor(t, out, "drawer-clip")
				for _, want := range tt.clipTokensContain {
					a.Contains(tokens, want)
				}
				for _, not := range tt.clipTokensNotIn {
					a.NotContains(tokens, not)
				}
			}
			if len(tt.contentTokensContain) > 0 || len(tt.contentTokensNotIn) > 0 {
				tokens := classTokensFor(t, out, "drawer-content")
				for _, want := range tt.contentTokensContain {
					a.Contains(tokens, want)
				}
				for _, not := range tt.contentTokensNotIn {
					a.NotContains(tokens, not)
				}
			}
		})
	}
}

func TestDrawerUnstyled(t *testing.T) {
	a := assert.New(t)
	var buf bytes.Buffer
	in := UnstyledProps{
		Props:   Props{ID: "nav", Label: "Navigation", Open: true, Side: SideLeft},
		Classes: Classes{Aside: "legacy-aside", Backdrop: "legacy-backdrop", Clip: "legacy-clip", Content: "legacy-content"},
	}
	ctx := templ.WithChildren(context.Background(), templ.Raw("<p>contents</p>"))
	require.NoError(t, DrawerUnstyled(in).Render(ctx, &buf))
	out := buf.String()

	a.Contains(out, `<div class="legacy-backdrop" data-drawer-backdrop data-drawer-for="nav"></div>`)
	a.Contains(out, `class="legacy-aside"`)
	a.Contains(out, `data-drawer-open`)
	a.Contains(out, `<div class="legacy-clip" data-slot="drawer-clip"><div class="legacy-content" data-slot="drawer-content"><p>contents</p></div></div>`)
	a.NotContains(out, "fixed", "the headless drawer brings no classes of its own")
}

// TestDrawerRecordsKeepToTheirBreakpoints holds the two records apart: on
// every combination of the props that shape the classes, a class that reads
// the compact record (data-drawer-open) applies only below docked, and one
// that reads the docked record (data-docked) only from docked up, so opening
// the phone sheet never moves a docked panel and collapsing a docked panel
// never moves the sheet.
func TestDrawerRecordsKeepToTheirBreakpoints(t *testing.T) {
	classAttr := regexp.MustCompile(`class="([^"]*)"`)
	for _, collapsed := range []string{"", CollapsedHidden, "3.5rem"} {
		for _, docked := range []Docked{DockedExpanded, DockedCollapsed, DockedPeek} {
			for _, side := range []Side{SideLeft, SideRight} {
				for _, compact := range []Compact{CompactModal, CompactView} {
					for _, sheet := range []Side{"", SideBottom} {
						in := Props{CollapsedWidth: collapsed, Compact: compact, CompactSide: sheet, Control: ControlSelf, Docked: docked, ID: "d", Label: "L", Side: side, Width: "16rem"}
						t.Run(fmt.Sprintf("%q/%s/%s/%s/%s", collapsed, docked, side, compact, sheet), func(t *testing.T) {
							var buf bytes.Buffer
							require.NoError(t, Drawer(in).Render(context.Background(), &buf))
							for _, m := range classAttr.FindAllStringSubmatch(buf.String(), -1) {
								for _, token := range strings.Fields(m[1]) {
									if strings.Contains(token, "[drawer-open]") {
										assert.Contains(t, token, "max-docked:", "a class reading the compact record must apply only below docked")
									}
									if strings.Contains(token, "[docked=") {
										assert.True(t, strings.Contains(token, "docked:") && !strings.Contains(token, "max-docked:"), "%s: a class reading the docked record must apply only from docked up", token)
									}
								}
							}
						})
					}
				}
			}
		}
	}
}
