package swiperow

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
)

func TestAttributes(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		out   templ.Attributes
	}{
		{
			_name: "defaults",
			in:    Props{},
			out:   templ.Attributes{"data-swipe": "closed", "data-swipe-commit-at": "50"},
		},
		{
			_name: "overrides",
			in:    Props{CommitAt: 75, OpenAt: 30, SlopPx: 12},
			out:   templ.Attributes{"data-pan-slop-px": "12", "data-swipe": "closed", "data-swipe-commit-at": "75", "data-swipe-open-at": "30"},
		},
		{
			_name: "a negative override keeps the default, and a negative open or slop writes none",
			in:    Props{CommitAt: -5, OpenAt: -1, SlopPx: -3},
			out:   templ.Attributes{"data-swipe": "closed", "data-swipe-commit-at": "50"},
		},
		{
			_name: "one override keeps the other defaults",
			in:    Props{CommitAt: 90},
			out:   templ.Attributes{"data-swipe": "closed", "data-swipe-commit-at": "90"},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.out, Attributes(tt.in))
		})
	}
}

func TestTrayAttributes(t *testing.T) {
	assert.Equal(t, templ.Attributes{"data-swipe-part": "tray"}, TrayAttributes())
}

func TestClassesCarryTheirKeyTokens(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		want  []string
	}{
		{
			_name: "row",
			in:    RowClass,
			want: []string{
				"group/swipe",
				"touch:overflow-hidden",
				"touch:[touch-action:pan-y]",
				"touch:supports-[touch-action:pan-y_pinch-zoom]:[touch-action:pan-y_pinch-zoom]",
				"swipe-content:translate-x-[var(--swipe-x,0px)]",
				"data-[swipe-dragging]:swipe-content:transition-none",
				"motion-reduce:swipe-content:transition-none",
			},
		},
		{
			_name: "tray",
			in:    TrayClass,
			want: []string{
				"touch:absolute",
				"touch:right-0",
				"touch:[clip-path:inset(0_0_0_max(0px,calc(100%-var(--swipe-distance))))]",
				"touch:data-[swipe-side=right]:left-0",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			got := map[string]bool{}
			for _, token := range strings.Fields(tt.in) {
				got[token] = true
			}
			for _, w := range tt.want {
				assert.True(t, got[w], "missing %q", w)
			}
		})
	}
}

// A closed tray is hidden by its clip alone. Hiding it any other way --
// visibility, display, aria-hidden -- would take its actions out of the tab
// order and away from a screen reader on a touch screen, and touch-action
// must be one iOS Safari parses on its own.
func TestClassesKeepTheTrayReachable(t *testing.T) {
	for _, token := range strings.Fields(TrayClass) {
		for _, banned := range []string{"invisible", "visible", "hidden", "sr-only", "visibility"} {
			assert.NotContains(t, token, banned, "tray token %q hides its actions from assistive tech", token)
		}
	}
	for _, token := range strings.Fields(RowClass) {
		if strings.HasPrefix(token, "touch:") && !strings.Contains(token, "supports-") {
			assert.NotContains(t, token, "pinch-zoom", "an unguarded pinch-zoom invalidates touch-action in WebKit")
		}
	}
}

// Every utility has to be gated on a touch screen: a pointer screen keeps its
// hover cluster exactly as it was.
func TestClassesOnlyApplyOnTouch(t *testing.T) {
	for _, class := range []string{RowClass, TrayClass} {
		for _, token := range strings.Fields(class) {
			gated := strings.HasPrefix(token, "touch:") ||
				strings.HasPrefix(token, "swipe-content:") ||
				strings.Contains(token, ":swipe-content:") ||
				token == "group/swipe" || token == "group/swipe-tray"
			assert.True(t, gated, "ungated token %q", token)
		}
	}
}
