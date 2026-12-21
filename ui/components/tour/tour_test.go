package tour

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(context.Background(), &buf))
	return buf.String()
}

var testSteps = []Step{
	{Advance: AdvanceNext, Anchor: "inbox", Body: "Mail that needs you.", Name: "important", Reveal: RevealSidebar, Side: SideRight, Title: "Important"},
	{Advance: AdvanceAnchor, Anchor: "prompts", Body: "Here it is.", Focus: "prompt-field", Name: "prompts", Pad: true, Ready: "reply", Reveal: RevealChat, Side: SideLeft, Title: "Your answer", WaitingBody: "Hold on.", WaitingTitle: "Working"},
}

func TestTour(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name:    "a tour not yet started opens on the welcome dialog",
			in:       Props{ID: "t", Name: "first-run", SaveURL: "/in/tours/first-run", Steps: testSteps, Welcome: Welcome{Body: "Hello there.", Title: "Welcome"}},
			contains: []string{`id="t" data-slot="tour" data-name="first-run" data-save-url="/in/tours/first-run" data-step="welcome"`, `data-slot="tour-welcome" aria-labelledby="t-welcome-title" aria-describedby="t-welcome-body"`, `>Welcome</h2>`, `>Hello there.</p>`, `data-action="start"`, `Show me around`},
		},
		{
			_name: "a welcome form renders between the body and the actions, posting to its action",
			in: Props{ID: "t", Steps: testSteps, Welcome: Welcome{
				Body:       "Hello there.",
				Form:       templ.Raw(`<textarea name="goal"></textarea>`),
				FormAction: "/in/onboarding-survey",
				Title:      "Welcome",
			}},
			contains: []string{`>Hello there.</p><form class="mt-4 grid gap-4" data-slot="tour-welcome-form" action="/in/onboarding-survey" method="post"><textarea name="goal"></textarea></form>`},
		},
		{
			_name: "without a form the welcome dialog has none",
			in:    Props{ID: "t", Steps: testSteps, Welcome: Welcome{Body: "Hello there.", Title: "Welcome"}},
			notIn: []string{`tour-welcome-form`},
		},
		{
			_name:    "a saved step resumes there",
			in:       Props{ID: "t", Step: "prompts", Steps: testSteps},
			contains: []string{`data-step="prompts"`},
			notIn:    []string{`data-step="welcome"`},
		},
		{
			_name: "each step carries its anchor, focus and ready targets, advance, reveal and side, with empty targets rendered, and is marked padded only when it pads",
			in:    Props{ID: "t", Steps: testSteps},
			contains: []string{
				`id="t-important" popover="manual"`,
				`data-slot="tour-step" data-name="important" data-anchor="inbox" data-focus="" data-ready="" data-advance="next" data-reveal="sidebar" data-side="right" data-side-offset="8"`,
				`data-slot="tour-step" data-name="prompts" data-anchor="prompts" data-focus="prompt-field" data-padded data-ready="reply" data-advance="anchor" data-reveal="chat" data-side="left" data-side-offset="8"`,
			},
		},
		{
			_name: "a step with a ready target opens on its waiting text, its own text held in a template for when the target shows",
			in:    Props{ID: "t", Steps: testSteps},
			contains: []string{
				`<p id="t-prompts-title" class="type-title-100" data-slot="tour-title">Working</p>`,
				`<p id="t-prompts-body" class="mt-1 type-body-200 text-muted-foreground" data-slot="tour-description">Hold on.</p>`,
				`<template data-slot="tour-ready"><p id="t-prompts-title" class="type-title-100" data-slot="tour-title">Your answer</p>`,
				`>Here it is.</p>`,
			},
		},
		{
			_name: "the overlay renders hidden, above the page and out of the accessibility tree, its dim both painting and taking clicks",
			in:    Props{ID: "t", Steps: testSteps},
			contains: []string{
				`<svg class="pointer-events-none fixed inset-0 z-[10000] hidden size-full`,
				`data-slot="tour-overlay" aria-hidden="true"`,
				`<path class="pointer-events-auto fill-(--scrim)" data-slot="tour-overlay-dim" fill-rule="evenodd"></path>`,
			},
			notIn: []string{`data-open`, `tour-overlay-shield`},
		},
		{
			_name:    "steps count themselves and only the last says Done",
			in:       Props{ID: "t", Steps: testSteps},
			contains: []string{`1 of 2`, `2 of 2`, `data-action="next"`, `data-action="done"`, `>Done<`},
		},
		{
			_name:    "a popup is a dialog labelled by its title and body",
			in:       Props{ID: "t", Steps: testSteps},
			contains: []string{`role="dialog" tabindex="-1"`, `aria-labelledby="t-important-title" aria-describedby="t-important-body"`, `data-slot="tour-arrow" data-side="right" aria-hidden="true"`},
		},
		{
			_name:    "an announcer reads out each step, since focus goes to the page rather than the popup",
			in:       Props{ID: "t", Steps: testSteps},
			contains: []string{`aria-live="polite" data-slot="tour-announcer"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := render(t, Tour(tt.in))
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(out, unwanted)
			}
		})
	}
}

func TestSkipTourLeavesTheLastStep(t *testing.T) {
	out := render(t, Tour(Props{ID: "t", Steps: testSteps}))
	assert.New(t).Equal(len(testSteps)-1, strings.Count(out, "Skip tour"), "every step but the last offers Skip tour, since Done already ends it")
}

func TestAnchor(t *testing.T) {
	assert.New(t).Equal(templ.Attributes{"data-tour-anchor": "new-chat"}, Anchor("new-chat"))
}
