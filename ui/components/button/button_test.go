package button

import (
	"bytes"
	"context"
	htmlesc "html"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/housecat-inc/scratch/ui/icons"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/kbd"
)

func TestButton(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		// class holds whole classes the element carries; contains and notIn
		// match anywhere in the markup.
		class    []string
		contains []string
		notClass []string
		notIn    []string
	}{
		{
			_name:    "the data-slot marker survives a templui reinstall of button.templ",
			in:       Props{},
			contains: []string{`data-slot="button"`},
		},
		{
			_name:    "default variant and size",
			in:       Props{},
			contains: []string{`type="button"`, `data-size="default"`, `data-variant="default"`},
		},
		{
			_name:    "the default variant and size each resolve to one utility",
			in:       Props{},
			contains: []string{"button-variant-default", "button-size-default"},
		},
		{
			_name:    "a variant is one utility that sets the paint variables, not a bundle of paint classes",
			in:       Props{Variant: VariantOutline},
			contains: []string{"button-variant-outline", "bg-(--button-bg)"},
			notClass: []string{"bg-background", "bg-primary"},
		},
		{
			_name: "untyped paint classes survive the merge beside the type utility and each other",
			in:    Props{},
			contains: []string{
				"type-body-200-medium", "text-(--button-fg)",
				"border-[length:var(--button-border-width)]", "border-(--button-border)",
			},
		},
		{
			_name: "a shortcut sits in the end glyph slot and paints from the button's variables",
			in:    Props{Kbd: []kbd.Key{kbd.KeyMod, "K"}},
			contains: []string{
				`<span data-slot="button-glyph" data-position="end"><kbd`,
				`data-slot="kbd-block"`,
				`data-variant="inverse"`,
				"border-(--button-kbd-border)", "text-(--button-kbd-fg)",
				"pe-[var(--button-px-icon)]",
			},
			notIn: []string{"border-primary-foreground/40", "text-primary-foreground/80"},
		},
		{
			_name:    "a shortcut on a destructive button names the inverse surface too",
			in:       Props{Kbd: []kbd.Key{"Del"}, Variant: VariantDestructive},
			contains: []string{`data-variant="inverse"`, "text-(--button-kbd-fg)"},
		},
		{
			_name:    "a shortcut on an outline button names the default surface and paints from the same variables",
			in:       Props{Kbd: []kbd.Key{"K"}, Variant: VariantOutline},
			contains: []string{`data-slot="kbd-block" data-size="default" data-variant="default"`, "border-(--button-kbd-border)", "text-(--button-kbd-fg)"},
			notIn:    []string{`data-variant="inverse"`, "border-border", "text-muted-foreground"},
		},
		{
			_name:    "a small button pads its end like an end icon, from its own size's variable",
			in:       Props{Kbd: []kbd.Key{"K"}, Size: SizeSm},
			contains: []string{"button-size-sm", "pe-[var(--button-px-icon)]"},
		},
		{
			_name:    "destructive variant",
			in:       Props{Variant: VariantDestructive},
			contains: []string{"button-variant-destructive"},
			notClass: []string{"button-variant-default", "bg-destructive"},
		},
		{
			_name:    "outline variant",
			in:       Props{Variant: VariantOutline},
			contains: []string{"button-variant-outline"},
			notClass: []string{"button-variant-default", "bg-background", "text-primary-foreground"},
		},
		{
			_name:    "hover paints from the variant's hover variable",
			in:       Props{},
			contains: []string{"hover:bg-(--button-bg-hover)"},
			notIn:    []string{"hover:bg-primary"},
		},
		{
			_name:    "small size",
			in:       Props{Size: SizeSm},
			contains: []string{"button-size-sm", "h-[var(--button-h)]"},
			notClass: []string{"button-size-default", "h-8", "h-9"},
		},
		{
			_name: "caller classes win over the paint layer",
			in: Props{
				Class:   "bg-teal-600 h-10 shadow-none text-white border-amber-700 focus-visible:ring-destructive",
				Variant: VariantDefault,
			},
			contains: []string{"bg-teal-600", "h-10", "shadow-none", "text-white", "border-amber-700", "focus-visible:ring-destructive"},
			notClass: []string{
				"bg-(--button-bg)", "h-[var(--button-h)]", "shadow-(--button-shadow)",
				"text-(--button-fg)", "border-(--button-border)", "focus-visible:ring-(--button-ring)",
			},
		},
		{
			_name:    "unknown classes pass through the tailwind merge untouched",
			in:       Props{Class: "gm-wf-btn-primary rounded-full"},
			contains: []string{"gm-wf-btn-primary", "rounded-full"},
			notClass: []string{"rounded-md"},
		},
		{
			_name:    "a size utility under a prefix in Class sits beside the size's own",
			in:       Props{Class: "docked:button-size-default", Size: SizeSm},
			class:    []string{"button-size-sm", "docked:button-size-default"},
			contains: []string{`data-size="sm"`},
		},
		{
			_name:    "a bare variant utility in Class replaces the variant's own, and data-variant still names the prop",
			in:       Props{Class: "button-variant-secondary", Variant: VariantOutline},
			class:    []string{"button-variant-secondary"},
			contains: []string{`data-variant="outline"`},
			notClass: []string{"button-variant-outline"},
		},
		{
			_name: "a button utility under any Tailwind variant is allowed",
			in:    Props{Class: "aria-pressed:button-variant-default hover:button-size-sm", Variant: VariantSecondary},
			class: []string{"aria-pressed:button-variant-default", "hover:button-size-sm", "button-variant-secondary", "button-size-default"},
		},
		{
			_name: "a class that only starts like a button utility is untouched",
			in:    Props{Class: "button-group-item docked:px-6"},
			class: []string{"button-group-item", "docked:px-6", "button-size-default", "button-variant-default"},
		},
		{
			_name: "a button utility marked important is checked without the marker and renders as written",
			in:    Props{Class: "docked:button-size-sm!"},
			class: []string{"docked:button-size-sm!", "button-size-default"},
		},
		{
			_name: "an arbitrary property whose value names a button utility is untouched",
			in:    Props{Class: "[content:'a:button-size-zz'] docked:[content:'b:button-variant-zz']"},
			class: []string{"[content:'a:button-size-zz']", "docked:[content:'b:button-variant-zz']"},
		},
		{
			_name:    "full width",
			in:       Props{FullWidth: true},
			contains: []string{"w-full"},
		},
		{
			_name:    "a multiline button lets its label wrap and aligns it left",
			in:       Props{Multiline: true},
			contains: []string{"whitespace-normal", "text-left", "justify-start", "max-w-full"},
			notClass: []string{"whitespace-nowrap", "justify-center"},
		},
		{
			_name:    "a multiline button takes its size's height as a floor, not a fixed height, with the multiline padding",
			in:       Props{Multiline: true, Size: SizeSm},
			contains: []string{"min-h-[var(--button-h)]", "py-[var(--button-py-multiline)]"},
			notClass: []string{"h-[var(--button-h)]", "py-[var(--button-py)]"},
		},
		{
			_name:    "a multiline button pins the radius its one line would have had",
			in:       Props{Multiline: true, Size: SizeSm},
			contains: []string{"squircle-(--button-radius-multiline)"},
			notClass: []string{"squircle-(--button-radius)", "squircle-full"},
		},
		{
			_name:    "href renders an anchor with the same classes",
			in:       Props{Href: "/tasks"},
			contains: []string{"<a", `href="/tasks"`, "button-variant-default", "bg-(--button-bg)"},
			notIn:    []string{"<button"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)

			var buf bytes.Buffer
			r.NoError(Button(tt.in).Render(context.Background(), &buf))

			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, want := range tt.notIn {
				a.NotContains(out, want)
			}

			classes := renderedClasses(out)
			for _, want := range tt.class {
				a.Contains(classes, want)
			}
			for _, want := range tt.notClass {
				a.NotContains(classes, want)
			}
		})
	}
}

// A Class token naming one of Button's own utilities is written by hand, so
// one naming no size or variant is a mistake to report, not a class with no
// rule behind it to render.
func TestButtonRejectsUnknownUtilitiesInClass(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		err   string
	}{
		{_name: "a size under a prefix", in: Props{Class: "docked:button-size-larg"}, err: "larg"},
		{_name: "a bare variant", in: Props{Class: "px-2 button-variant-ghost"}, err: "ghost"},
		{_name: "a variant under a state prefix", in: Props{Class: "aria-pressed:button-variant-primary"}, err: "primary"},
		{_name: "a size marked important with a leading !", in: Props{Class: "!button-size-larg"}, err: "larg"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			err := Button(tt.in).Render(context.Background(), &bytes.Buffer{})
			a.ErrorContains(err, tt.err)
		})
	}
}

var classAttr = regexp.MustCompile(`class="([^"]*)"`)

// The class attribute arrives HTML-escaped, so an arbitrary-variant utility
// reaches this helper as "has-[&gt;svg]:px-3" and "[&amp;_svg]:shrink-0".
// Unescaping here is what lets a caller match the class Tailwind was given
// rather than its serialised form; a check written against the escaped text
// silently passes for every utility containing &, < or >.
func renderedClasses(out string) []string {
	m := classAttr.FindStringSubmatch(out)
	if m == nil {
		return nil
	}
	return strings.Fields(htmlesc.UnescapeString(m[1]))
}

func renderButtonWithLabel(t *testing.T, p Props, label string) string {
	t.Helper()
	r := require.New(t)
	var buf bytes.Buffer
	ctx := context.Background()
	if label != "" {
		ctx = templ.WithChildren(ctx, templ.Raw(label))
	}
	r.NoError(Button(p).Render(ctx, &buf))
	return buf.String()
}

func TestButtonIconSlots(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		label    string
		contains []string
		notIn    []string
	}{
		{
			_name:    "IconStart renders in its own slot before the label",
			in:       Props{IconStart: icons.Bold},
			label:    "Save",
			contains: []string{`data-slot="button-glyph" data-position="start"`, `data-slot="button-label"`},
		},
		{
			_name:    "IconEnd renders in its own slot after the label",
			in:       Props{IconEnd: icons.Bold},
			label:    "Save",
			contains: []string{`data-slot="button-glyph" data-position="end"`, `data-slot="button-label"`},
		},
		{
			_name: "both render, each under its own position",
			in:    Props{IconEnd: icons.GoForward, IconStart: icons.GoBack},
			label: "Continue",
			contains: []string{
				`data-slot="button-glyph" data-position="start"`,
				`data-slot="button-glyph" data-position="end"`,
				`data-slot="button-label"`,
			},
		},
		{
			_name: "an icon-only button carries no label slot",
			in:    Props{IconStart: icons.Bold},
			label: "",
			notIn: []string{`data-slot="button-label"`},
		},
		{
			_name: "no icon set draws no icon slot",
			in:    Props{},
			label: "Save",
			notIn: []string{`data-slot="button-glyph"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := renderButtonWithLabel(t, tt.in, tt.label)
			for _, want := range tt.contains {
				a.Contains(html, want)
			}
			for _, want := range tt.notIn {
				a.NotContains(html, want)
			}
		})
	}
}

func TestButtonIconOrder(t *testing.T) {
	a := assert.New(t)
	html := renderButtonWithLabel(t, Props{IconEnd: icons.GoForward, IconStart: icons.GoBack}, "Continue")

	start := strings.Index(html, `data-position="start"`)
	label := strings.Index(html, `data-slot="button-label"`)
	end := strings.Index(html, `data-position="end"`)

	r := require.New(t)
	r.NotEqual(-1, start)
	r.NotEqual(-1, label)
	r.NotEqual(-1, end)
	a.Less(start, label)
	a.Less(label, end)
}

// The tightened edge reads the size's variable, so the same class serves both
// sizes and a size that changes at a breakpoint takes its icon padding along.
func TestButtonPadding(t *testing.T) {
	const ps, pe = "ps-[var(--button-px-icon)]", "pe-[var(--button-px-icon)]"
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name:    "no icon leaves the size's base padding",
			in:       Props{},
			contains: []string{"px-[var(--button-px)]"},
			notIn:    []string{ps, pe},
		},
		{
			_name:    "a leading icon tightens only the leading edge",
			in:       Props{IconStart: icons.Bold},
			contains: []string{ps},
			notIn:    []string{pe},
		},
		{
			_name:    "a trailing icon tightens only the trailing edge",
			in:       Props{IconEnd: icons.Bold},
			contains: []string{pe},
			notIn:    []string{ps},
		},
		{
			_name:    "both icons tighten both edges",
			in:       Props{IconEnd: icons.GoForward, IconStart: icons.GoBack},
			contains: []string{ps, pe},
		},
		{
			_name:    "a small button tightens with the same class and its own size utility",
			in:       Props{IconEnd: icons.GoForward, IconStart: icons.GoBack, Size: SizeSm},
			contains: []string{"button-size-sm", ps, pe},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			html := renderButtonWithLabel(t, tt.in, "Save")
			classes := renderedClasses(html)
			for _, want := range tt.contains {
				a.Contains(classes, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(classes, unwanted)
			}
		})
	}
}

// buttonVariable is one --button-* variable a class reads.
var buttonVariable = regexp.MustCompile(`--button-[\w-]+`)

// buttonUtilities reads the button-<axis>-* utilities out of
// ui/css/button.css: each one's body, by the value it is named for.
func buttonUtilities(t *testing.T, axis string) map[string]string {
	t.Helper()
	css, err := os.ReadFile("../../css/button.css")
	require.NoError(t, err)
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`@utility button-`+axis+`-([\w-]+) \{([^}]*)\}`).FindAllStringSubmatch(string(css), -1) {
		out[m[1]] = m[2]
	}
	require.NotEmpty(t, out)
	return out
}

// variantPaint is what another component wears to match a Button variant, so
// it has to be exactly the classes Button itself paints that variant with.
func TestVariantPaintMatchesButton(t *testing.T) {
	for _, v := range variants {
		t.Run(string(v), func(t *testing.T) {
			a := assert.New(t)
			button := renderedClasses(renderButtonWithLabel(t, Props{Variant: v}, "Save"))
			for _, class := range strings.Fields(variantPaint(v)) {
				a.Contains(button, class)
			}
		})
	}
}

// The assertion joins the classes back into one string rather than passing the
// slice, because testify's NotContains compares a slice element for equality:
// against []string it asks whether some class *is* "has-[>svg]", and the class
// is "has-[>svg]:px-3", so the check passes whatever the button renders. A
// prefix this test guards has to be matched as a substring.
func TestButtonNeverEmitsHasSvg(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
	}{
		{_name: "no icon", in: Props{}},
		{_name: "a leading icon", in: Props{IconStart: icons.GoBack}},
		{_name: "a trailing icon", in: Props{IconEnd: icons.GoForward}},
		{_name: "both icons", in: Props{IconEnd: icons.GoForward, IconStart: icons.GoBack}},
		{_name: "no icon on a small button", in: Props{Size: SizeSm}},
		{_name: "a leading icon on a small button", in: Props{IconStart: icons.GoBack, Size: SizeSm}},
		{_name: "a trailing icon on a small button", in: Props{IconEnd: icons.GoForward, Size: SizeSm}},
		{_name: "both icons on a small button", in: Props{IconEnd: icons.GoForward, IconStart: icons.GoBack, Size: SizeSm}},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			classes := strings.Join(renderedClasses(renderButtonWithLabel(t, tt.in, "Save")), " ")
			a.NotContains(classes, "has-[>svg]")
		})
	}
}

// Every variant and size has one utility in ui/css/button.css, and every
// utility there names a variant or size: the stylesheet and the Go constants
// are two spellings of one list. The names are the ones Button renders for
// each constant, so an arm naming a utility the stylesheet lacks fails here.
func TestButtonValuesHaveUtilities(t *testing.T) {
	a := assert.New(t)
	var want, got []string
	for _, v := range variants {
		want = append(want, Props{Variant: v}.variantClasses())
	}
	sizeUtility := regexp.MustCompile(`\bbutton-size-[\w-]+`)
	for _, s := range sizes {
		want = append(want, sizeUtility.FindString(Props{Size: s}.sizeClasses()))
	}
	for _, axis := range []string{"size", "variant"} {
		for name := range buttonUtilities(t, axis) {
			got = append(got, "button-"+axis+"-"+name)
		}
	}
	a.ElementsMatch(want, got)
}

// The utilities tests and validate read sizes and variants, not the
// constants, so a constant missing from its list would have no utility held
// to the stylesheet and could not be named in Class. The lists are held to
// the constants here.
func TestValueListsHoldEveryConstant(t *testing.T) {
	a := assert.New(t)
	source, err := os.ReadFile("button.templ")
	require.NoError(t, err)
	declared := map[string][]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*\w+\s+(Size|Variant)\s*=\s*"([^"]*)"`).FindAllStringSubmatch(string(source), -1) {
		declared[m[1]] = append(declared[m[1]], m[2])
	}
	var listedSizes, listedVariants []string
	for _, s := range sizes {
		listedSizes = append(listedSizes, string(s))
	}
	for _, v := range variants {
		listedVariants = append(listedVariants, string(v))
	}
	a.ElementsMatch(declared["Size"], listedSizes)
	a.ElementsMatch(declared["Variant"], listedVariants)
}

// Each hover fill is a solid token, never an opacity of the fill it darkens,
// so a hovered button looks the same over any backdrop.
func TestButtonHoverIsSolid(t *testing.T) {
	for name, body := range buttonUtilities(t, "variant") {
		t.Run(name, func(t *testing.T) {
			a := assert.New(t)
			hover := regexp.MustCompile(`--button-bg-hover: ([^;]+);`).FindStringSubmatch(body)
			require.NotNil(t, hover, "variant sets no --button-bg-hover")
			a.NotContains(hover[1], "color-mix")
			a.NotContains(hover[1], "/")
		})
	}
}

// none is invalid as one item in box-shadow's comma-separated list (every
// other slot there holds a shadow value), which invalidates the whole
// property at computed-value time and erases the focus-visible ring that
// shares it with --button-shadow. A variant that paints no shadow spells that
// with Tailwind's own shadow-none value, 0 0 #0000, which is a valid list item.
func TestButtonShadowNeverNone(t *testing.T) {
	for name, body := range buttonUtilities(t, "variant") {
		t.Run(name, func(t *testing.T) {
			a := assert.New(t)
			shadow := regexp.MustCompile(`--button-shadow: ([^;]+);`).FindStringSubmatch(body)
			require.NotNil(t, shadow, "variant sets no --button-shadow")
			a.NotEqual("none", shadow[1])
		})
	}
}

// The chip's colours are the variant's: a filled variant, whose chip sits on
// an inverse surface, mixes them from the primary foreground, and the rest
// use the border and muted foreground a chip has on a light surface.
// kbdVariant draws the same line, so the two are held together here.
func TestButtonKbdPaintMatchesItsVariant(t *testing.T) {
	utilities := buttonUtilities(t, "variant")
	for _, v := range variants {
		t.Run(string(v), func(t *testing.T) {
			a := assert.New(t)
			body := utilities[string(v)]
			fg := regexp.MustCompile(`--button-kbd-fg: ([^;]+);`).FindStringSubmatch(body)
			border := regexp.MustCompile(`--button-kbd-border: ([^;]+);`).FindStringSubmatch(body)
			require.NotNil(t, fg, "variant sets no --button-kbd-fg")
			require.NotNil(t, border, "variant sets no --button-kbd-border")
			if (Props{Variant: v}).kbdVariant() == kbd.VariantInverse {
				a.Contains(fg[1], "var(--primary-foreground)")
				a.Contains(border[1], "var(--primary-foreground)")
			} else {
				a.Equal("var(--muted-foreground)", fg[1])
				a.Equal("var(--border)", border[1])
			}
		})
	}
}

// A variant that leaves a variable unset paints nothing for that property,
// so every variant block sets the whole set, and every size block likewise.
// Between them the two sets are every variable Button's classes read, the
// chip's paint included, so a variable a new paint class reads has to join
// one of them.
func TestButtonUtilitiesAreComplete(t *testing.T) {
	variables := map[string][]string{
		"variant": {"--button-bg", "--button-bg-hover", "--button-border", "--button-border-focus", "--button-border-width", "--button-decoration-hover", "--button-fg", "--button-kbd-border", "--button-kbd-fg", "--button-ring", "--button-shadow"},
		"size":    {"--button-gap", "--button-h", "--button-px", "--button-px-icon", "--button-py", "--button-py-multiline", "--button-radius", "--button-radius-multiline", "--button-squircle-amt"},
	}

	read := map[string]bool{}
	for _, p := range []Props{{}, {Multiline: true}, {IconEnd: icons.GoForward, IconStart: icons.GoBack}} {
		for _, name := range buttonVariable.FindAllString(p.classes()+" "+kbdPaint, -1) {
			read[name] = true
		}
	}
	var listed, readNames []string
	for _, vars := range variables {
		listed = append(listed, vars...)
	}
	for name := range read {
		readNames = append(readNames, name)
	}
	assert.ElementsMatch(t, listed, readNames, "the lists name exactly the variables Button's classes read")

	for axis, vars := range variables {
		for name, body := range buttonUtilities(t, axis) {
			t.Run(axis+"/"+name, func(t *testing.T) {
				a := assert.New(t)
				for _, v := range vars {
					a.Regexp(regexp.MustCompile(regexp.QuoteMeta(v)+`: [^;]+;`), body)
				}
			})
		}
	}
}

// TestButtonStates covers a stateful Button: every face renders and all but
// the current one is hidden, a text face shows its label and an icon face its
// glyph alone, the button's name and data-state follow the current face, and
// the children a caller passes give way to the faces.
func TestButtonStates(t *testing.T) {
	states := []IconState{
		{Label: "Chat", Name: "chat"},
		{Icon: icons.Send, Label: "Run selected tool", Name: "run"},
	}
	tests := []struct {
		_name string
		in    string
		out   []string
	}{
		{_name: "no State starts in the first", in: "", out: []string{
			`aria-label="Chat"`, `data-state="chat"`,
			`<span data-slot="button-state" data-name="chat" data-label="Chat" class="cap-trim supports-text-box:py-1">Chat</span>`,
			`<span data-slot="button-state" data-name="run" data-label="Run selected tool" data-icon-only hidden><svg`,
		}},
		{_name: "State picks the icon face", in: "run", out: []string{
			`aria-label="Run selected tool"`, `data-state="run"`,
			`<span data-slot="button-state" data-name="chat" data-label="Chat" hidden class="cap-trim supports-text-box:py-1">Chat</span>`,
			`<span data-slot="button-state" data-name="run" data-label="Run selected tool" data-icon-only><svg`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := renderButtonWithLabel(t, Props{Attributes: templ.Attributes{"aria-label": "ignored"}, State: tt.in, States: states}, "ignored child")
			for _, want := range tt.out {
				a.Contains(out, want)
			}
			a.NotContains(out, "ignored")
			a.NotContains(out, `data-slot="button-label"`)
			a.Contains(out, "has-[[data-slot=button-state][data-icon-only]:not([hidden])]:aspect-square")
		})
	}
}

func TestButtonPillShape(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		out   bool
	}{
		{_name: "small one-line button", in: Props{Size: SizeSm}, out: true},
		{_name: "small link uses the same pill", in: Props{Href: "/chat", Size: SizeSm}, out: true},
		{_name: "default size", in: Props{}, out: false},
		{_name: "default switches to small at docked", in: Props{Class: "docked:button-size-sm"}, out: true},
		{_name: "default switches to small below docked", in: Props{Class: "max-docked:button-size-sm"}, out: true},
		{_name: "bare small utility", in: Props{Class: "button-size-sm"}, out: true},
		{_name: "small utility with important marker", in: Props{Class: "docked:button-size-sm!"}, out: true},
		{_name: "small utility with leading important marker", in: Props{Class: "docked:!button-size-sm"}, out: true},
		{_name: "small utility under an arbitrary variant", in: Props{Class: "data-[mode=a:b]:button-size-sm"}, out: true},
		{_name: "small text inside an arbitrary value is untouched", in: Props{Class: "[content:'button-size-sm']"}, out: false},
		{_name: "responsive small wrapped label", in: Props{Class: "docked:button-size-sm", Multiline: true}, out: false},
		{_name: "explicit shape overrides responsive small", in: Props{Class: "docked:button-size-sm rounded-none"}, out: false},
		{_name: "small wrapped label", in: Props{Size: SizeSm, Multiline: true}, out: false},
		{_name: "size changes at a breakpoint", in: Props{Size: SizeSm, Class: "docked:button-size-default"}, out: true},
		{_name: "variant changes at a breakpoint", in: Props{Size: SizeSm, Class: "docked:button-variant-outline"}, out: true},
		{_name: "caller overrides the shape", in: Props{Size: SizeSm, Class: "rounded-none"}, out: false},
		{_name: "caller overrides the squircle", in: Props{Size: SizeSm, Class: "squircle-lg"}, out: false},
		{_name: "caller overrides one end", in: Props{Size: SizeSm, Class: "rounded-l-none"}, out: true},
		{_name: "caller changes the shape on hover", in: Props{Size: SizeSm, Class: "hover:rounded-none"}, out: true},
		{_name: "caller changes the squircle amount", in: Props{Size: SizeSm, Class: "squircle-amt-2"}, out: true},
		{_name: "caller positions the button", in: Props{Size: SizeSm, Class: "absolute"}, out: true},
		{_name: "caller positions the button at a breakpoint", in: Props{Size: SizeSm, Class: "docked:fixed"}, out: true},
		{_name: "caller adjusts pill shaping", in: Props{Size: SizeSm, Class: "squircle-pill-arc-setback-30"}, out: true},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			classes := renderedClasses(renderButtonWithLabel(t, tt.in, "Save"))
			assert.Equal(t, tt.out, slices.Contains(classes, "squircle-pill"))
		})
	}
}
