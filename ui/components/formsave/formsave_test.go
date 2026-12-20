package formsave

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

// TestSubmit covers the primary button a formsave form
// ends with: a status for a failed save, then a button with a face for each
// state formfeedback.ts moves it through.
func TestSubmit(t *testing.T) {
	tests := []struct {
		_name string
		in    templ.Component
		out   []string
	}{
		{
			_name: "a save button",
			in:    Submit(SubmitProps{Label: "Save"}),
			out: []string{
				`<p data-slot="form-status" role="status" aria-live="polite"`,
				`data-form-submit`,
				`data-form-done="Saved"`,
				`data-state="idle"`,
				`data-name="idle" data-label="Save"`,
				`data-name="pending" data-label="Saving…"`,
				`data-name="saved" data-label="✓ Saved"`,
			},
		},
		{
			_name: "an action that isn't a save",
			in:    Submit(SubmitProps{Done: "Started", Label: "Run now", Pending: "Starting…"}),
			out: []string{
				`data-form-done="Started"`,
				`data-name="idle" data-label="Run now"`,
				`data-name="pending" data-label="Starting…"`,
				`data-name="saved" data-label="✓ Started"`,
			},
		},
		{
			_name: "a preview drawn pending is aria-disabled",
			in:    Submit(SubmitProps{Label: "Save", State: "pending"}),
			out:   []string{`aria-disabled="true"`, `data-state="pending"`},
		},
		{
			_name: "a save that failed draws its message in the status",
			in:    Submit(SubmitProps{Label: "Save", Status: Status{Kind: StatusError, Message: "timezone is invalid"}}),
			out:   []string{`data-state="error"`, `>timezone is invalid</p>`},
		},
		{
			_name: "a save that only partly worked draws a warning",
			in:    Submit(SubmitProps{Label: "Save", Status: Status{Kind: StatusWarning, Message: "Saved, but sync could not start"}}),
			out:   []string{`data-state="warning"`, `>Saved, but sync could not start</p>`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			html := render(t, tt.in)
			a := assert.New(t)
			for _, want := range tt.out {
				a.Contains(html, want)
			}
			a.Less(strings.Index(html, `data-slot="form-status"`), strings.Index(html, `data-form-submit`), "the status sits before the button")
		})
	}
}

// TestSettingsForm covers the htmx attributes a formsave form
// posts with: only the form is picked out of the answer and morphed back,
// by a selector that is its id.
func TestForm(t *testing.T) {
	base := templ.Attributes{
		"action":             "/settings/profile",
		"data-form-feedback": "",
		"hx-headers":         `{"HX-Form-Save":"true"}`,
		"hx-post":            "/settings/profile",
		"hx-status:422":      "swap:outerMorph",
		"hx-status:4xx":      "swap:none",
		"hx-status:5xx":      "swap:none",
		"hx-swap":            "outerMorph",
		"hx-sync":            "this:drop",
		"hx-target":          "this",
		"method":             "post",
	}
	with := func(extra templ.Attributes) templ.Attributes {
		out := templ.Attributes{}
		for k, v := range base {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	tests := []struct {
		_name string
		in    templ.Attributes
		out   templ.Attributes
	}{
		{
			_name: "a form selects itself by its id",
			in:    Form("profile-timezone-form", "/settings/profile"),
			out:   with(templ.Attributes{"hx-select": "#profile-timezone-form", "id": "profile-timezone-form"}),
		},
		{
			_name: "an id with a selector's own characters is escaped in the selector",
			in:    Form("view.a:b", "/settings/profile"),
			out:   with(templ.Attributes{"hx-select": `#view\.a\:b`, "id": "view.a:b"}),
		},
		{
			_name: "an id that starts with a digit is escaped in the selector",
			in:    Form("7-form", "/settings/profile"),
			out:   with(templ.Attributes{"hx-select": `#\37 -form`, "id": "7-form"}),
		},
		{
			_name: "a save that changes other regions morphs them in too",
			in:    Form("a-form", "/settings/profile", Also("a-table", "b-table")),
			out:   with(templ.Attributes{"hx-select": "#a-form", "hx-select-oob": "#a-table:outerMorph,#b-table:outerMorph", "id": "a-form"}),
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.out, tt.in)
		})
	}
}

// TestAlsoSkipsSplitIDs covers an id htmx would split in
// hx-select-oob, at a comma or a colon, escaped or not: the render leaves
// that region out of the morph rather than panic or send a selector that
// would land on the wrong element.
func TestAlsoSkipsSplitIDs(t *testing.T) {
	for _, id := range []string{"a,b", "a:b"} {
		t.Run(id, func(t *testing.T) {
			attrs := templ.Attributes{}
			assert.NotPanics(t, func() { Also("ok", id)(attrs) })
			assert.Equal(t, "#ok:outerMorph", attrs["hx-select-oob"], "the valid id still morphs")
		})
	}
	attrs := templ.Attributes{}
	assert.NotPanics(t, func() { Also("a,b", "x:y")(attrs) })
	assert.NotContains(t, attrs, "hx-select-oob", "no id survives, so there is nothing to morph")

	attrs = templ.Attributes{}
	Also("mail-settings-sections", "edit-shared-view-id-leads-title")(attrs)
	assert.Equal(t, "#mail-settings-sections:outerMorph,#edit-shared-view-id-leads-title:outerMorph", attrs["hx-select-oob"])
}

// TestFormButton covers a Delete's attributes: it posts its form's
// fields to its own action from the button, morphs the form back in as the
// form's save does, with the same other regions, and shares the form's
// queue; formaction stays for a post without htmx.
func TestFormButton(t *testing.T) {
	assert.Equal(t, templ.Attributes{
		"data-form-feedback": "",
		"formaction":         "/settings/mail/search/delete",
		"formmethod":         "post",
		"hx-headers":         `{"HX-Form-Save":"true"}`,
		"hx-post":            "/settings/mail/search/delete",
		"hx-select":          "#a-form",
		"hx-select-oob":      "#a-table:outerMorph",
		"hx-status:422":      "swap:outerMorph",
		"hx-status:4xx":      "swap:none",
		"hx-status:5xx":      "swap:none",
		"hx-swap":            "outerMorph",
		"hx-sync":            "closest form:drop",
		"hx-target":          "closest form",
	}, FormButton("a-form", "/settings/mail/search/delete", Also("a-table")))
}

// TestDanger covers the destructive button: an outline submit in the
// destructive colour with the attributes it is handed.
func TestDanger(t *testing.T) {
	html := render(t, Danger("Delete", FormButton("a-form", "/delete")))
	for _, want := range []string{`type="submit"`, `data-variant="outline"`, `text-destructive`, `formaction="/delete"`, `hx-post="/delete"`, `>Delete`} {
		assert.Contains(t, html, want)
	}
	assert.NotContains(t, html, `data-form-submit`, "a Danger button never shows ✓")
}
