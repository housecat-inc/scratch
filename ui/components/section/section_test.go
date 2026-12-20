package section

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.New(t).NoError(c.Render(context.Background(), &buf))
	return buf.String()
}

func TestSection(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "the stack divides and spaces its children, flush at both ends",
			in:       Stack(),
			contains: []string{`data-slot="section-stack"`, `divide-y`, `*:py-6`, `*:first:pt-0`, `*:last:pb-0`},
		},
		{
			_name:    "a titled section is labelled by its heading",
			in:       Section(Props{ID: "sig", Title: "Signature"}),
			contains: []string{`<section id="sig" aria-labelledby="sig-title" data-slot="section"`, `<h2 id="sig-title" data-slot="section-title" class="type-body-300-heavy text-foreground">Signature</h2>`},
			notIn:    []string{`section-description`, `section-actions`, `section-footer`},
		},
		{
			_name:    "the description sits under the heading and actions beside it",
			in:       Section(Props{Actions: templ.Raw(`<a data-test-edit></a>`), Description: "What this is for.", ID: "s", Title: "S"}),
			contains: []string{`<p data-slot="section-description" class="type-body-200 text-muted-foreground">What this is for.</p>`, `data-slot="section-actions"`, `data-test-edit`},
		},
		{
			_name:    "a destructive action leads the footer, after a hidden submit that Enter presses instead",
			in:       Section(Props{Danger: templ.Raw(`<button formaction="/delete" data-test-delete></button>`), Footer: templ.Raw(`<button data-test-save></button>`), ID: "s"}),
			contains: []string{`<button type="submit" tabindex="-1" aria-hidden="true" class="sr-only" data-slot="section-default-submit"></button><button formaction="/delete" data-test-delete></button><button data-test-save></button></footer>`},
		},
		{
			_name:    "a secondary submit with a formaction of its own leaves Enter to a hidden plain submit",
			in:       Section(Props{DefaultSubmit: true, Footer: templ.Raw(`<button formaction="/preview" data-test-preview></button><button data-test-save></button>`), ID: "s"}),
			contains: []string{`<button type="submit" tabindex="-1" aria-hidden="true" class="sr-only" data-slot="section-default-submit"></button><button formaction="/preview" data-test-preview></button><button data-test-save></button></footer>`},
		},
		{
			_name:    "a section without an ID draws no id, which would change with every render",
			in:       Section(Props{Title: "Signature"}),
			contains: []string{`<section data-slot="section"`, `<h2 data-slot="section-title"`},
			notIn:    []string{` id=`, `aria-labelledby`},
		},
		{
			_name:    "a footer class is merged into the footer's",
			in:       Section(Props{Footer: templ.Raw(`<button></button>`), FooterClass: "max-md:hidden", ID: "s"}),
			contains: []string{`max-md:hidden`},
		},
		{
			_name:    "the footer puts its buttons at the right edge",
			in:       Section(Props{Footer: templ.Raw(`<button data-test-save></button>`), ID: "s"}),
			contains: []string{`data-slot="section-footer"`, `justify-end`, `data-test-save`},
			notIn:    []string{`section-header`, `aria-labelledby`, `section-default-submit`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			// Whitespace between tags is the template's layout, not the markup's.
			got := regexp.MustCompile(`>\s+<`).ReplaceAllString(render(t, tt.in), "><")
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
}
