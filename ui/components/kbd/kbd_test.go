package kbd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKbdInline(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "a combination nests one kbd per key",
			in:    Props{Keys: []Key{"Shift", "K"}},
			contains: []string{
				`<kbd class="`,
				`data-slot="kbd-inline"`,
				`<kbd data-slot="kbd-key">Shift</kbd>`,
				`<kbd data-slot="kbd-key">K</kbd>`,
			},
		},
		{
			_name: "the modifier draws command on a Mac and Ctrl elsewhere",
			in:    Props{Keys: []Key{KeyMod, "K"}},
			contains: []string{
				`mac:inline-block`,
				`<span aria-hidden="true">⌘</span>`,
				`<span class="sr-only">Command</span>`,
				`<kbd class="mac:hidden" data-slot="kbd-key">Ctrl</kbd>`,
			},
			notIn: []string{`>mod<`},
		},
		{
			_name:    "default suits a light surface",
			in:       Props{Keys: []Key{"K"}},
			contains: []string{`data-variant="default"`, "border-border", "text-muted-foreground"},
		},
		{
			_name:    "inverse suits a filled surface",
			in:       Props{Keys: []Key{"K"}, Variant: VariantInverse},
			contains: []string{`data-variant="inverse"`, "border-primary-foreground/40", "text-primary-foreground/80"},
			notIn:    []string{"text-muted-foreground"},
		},
		{
			_name:    "the command glyph uses the system font",
			in:       Props{Keys: []Key{KeyMod}},
			contains: []string{`[font-family:system-ui]`, `⌘</span>`},
			notIn:    []string{`<svg`},
		},
		{
			_name:    "styles with the code type and merges a caller's class",
			in:       Props{Class: "type-code-200", Keys: []Key{"K"}},
			contains: []string{"type-code-200"},
			notIn:    []string{"type-code-100-heavy", "text-xs", "font-mono"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(KbdInline(tt.in).Render(context.Background(), &buf))
			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.False(strings.Contains(out, unwanted), unwanted)
			}
		})
	}
}

func TestKbdBlock(t *testing.T) {
	for _, tt := range []struct {
		_name string
		in    BlockProps
		out   string
	}{
		{_name: "small", in: BlockProps{Size: SizeSm}, out: `data-size="sm"`},
		{_name: "default", in: BlockProps{}, out: `data-size="default"`},
		{_name: "large", in: BlockProps{Size: SizeLg}, out: `data-size="lg"`},
		{_name: "unknown size falls back to default", in: BlockProps{Size: "unknown"}, out: `data-size="default"`},
	} {
		t.Run(tt._name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, KbdBlock(tt.in).Render(context.Background(), &out))
			assert.Contains(t, out.String(), `data-slot="kbd-block"`)
			assert.Contains(t, out.String(), tt.out)
		})
	}
}

func TestKeyboardGenericKeyLabels(t *testing.T) {
	for _, tc := range []struct {
		key    Key
		labels []string
	}{
		{KeyAlt, []string{">Option</kbd>", ">Alt</kbd>", "mac:inline", "mac:hidden"}},
		{KeyControl, []string{">Control</kbd>", ">Ctrl</kbd>", "mac:inline", "mac:hidden"}},
		{KeyMeta, []string{">Command</kbd>", ">Meta</kbd>"}},
		{KeyShift, []string{">Shift</kbd>"}},
		{KeyArrowUp, []string{">↑</kbd>"}},
		{KeyArrowDown, []string{">↓</kbd>"}},
	} {
		t.Run(string(tc.key), func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, KbdInline(Props{Keys: []Key{tc.key}}).Render(context.Background(), &buf))
			for _, label := range tc.labels {
				assert.Contains(t, buf.String(), label)
			}
		})
	}
}
