package formsave

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeedback(t *testing.T) {
	fb := Feedback{
		Fields: map[string]string{"timezone": "Choose a timezone from the list"},
		Form:   "profile-timezone-form",
		Status: Status{Kind: StatusError, Message: "timezone is invalid"},
		Values: url.Values{"timezone": {"Mars/Base"}},
	}
	tests := []struct {
		_name string
		got   any
		out   any
	}{
		{_name: "the rejected form's status", got: fb.StatusFor("profile-timezone-form"), out: fb.Status},
		{_name: "another form's status is empty", got: fb.StatusFor("profile-crm-form"), out: Status{}},
		{_name: "the rejected form's field error", got: fb.FieldError("profile-timezone-form", "timezone"), out: "Choose a timezone from the list"},
		{_name: "another form's field error is empty", got: fb.FieldError("profile-crm-form", "timezone"), out: ""},
		{_name: "the submitted value wins for the rejected form", got: fb.Value("profile-timezone-form", "timezone", "UTC"), out: "Mars/Base"},
		{_name: "the stored value for another form", got: fb.Value("profile-crm-form", "timezone", "UTC"), out: "UTC"},
		{_name: "the stored value when the field wasn't submitted", got: fb.Value("profile-timezone-form", "other", "x"), out: "x"},
		{_name: "a submitted box is checked for the rejected form", got: Feedback{Form: "f", Values: url.Values{"box": {"on"}}}.Checked("f", "box", false), out: true},
		{_name: "a box left out is unchecked for the rejected form", got: Feedback{Form: "f", Values: url.Values{"other": {"x"}}}.Checked("f", "box", true), out: false},
		{_name: "another form's box keeps what is stored", got: Feedback{Form: "f", Values: url.Values{}}.Checked("g", "box", true), out: true},
		{_name: "a rejection without values keeps what is stored", got: Feedback{Form: "f"}.Checked("f", "box", true), out: true},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) { assert.Equal(t, tt.out, tt.got) })
	}
}
