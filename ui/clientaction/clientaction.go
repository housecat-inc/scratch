// Package clientaction names the client actions (GLOSSARY.md) a page declares
// on an element for the browser to carry out. The names are defined here
// once; ui/cmd/browserschemas generates them as the Effect Schema
// Wire.ClientAction, whose literal union ui/dom/client_actions.ts defines a
// handler for each of, so a name added here without its behavior, or a
// behavior left without a name, fails the type check.
//
// An element declares its actions with Attributes, never by writing the
// attribute itself, so a name the browser does not know can't be written: a
// source test (app/srv/csp_templates_test.go) fails on the attribute written
// anywhere else, and the browser logs an unknown name it meets.
package clientaction

import (
	"strings"

	"github.com/a-h/templ"
)

// Attribute holds an element's client actions, separated by spaces.
const Attribute = "data-client-action"

// Name is a client action.
type Name string

const (
	// CaretEnd puts a textarea's caret after its text when it takes focus.
	CaretEnd Name = "caret-end"
	// ChatDeleteCancel closes the chat delete confirm it sits in and puts
	// focus back on the chat's Delete.
	ChatDeleteCancel Name = "chat-delete-cancel"
	// ChatDeleteOpen opens the chat delete confirm its aria-controls names.
	ChatDeleteOpen Name = "chat-delete-open"
	// ChatDeleteSubmit keeps focus on the confirm's Delete once its request
	// ends, while the confirm is still shown.
	ChatDeleteSubmit Name = "chat-delete-submit"
	// ChatStop is the chat composer's Stop: a click puts focus back in the
	// prompt, a Stop with nothing to stop sends nothing, and a Stop that fails
	// says so above the prompt.
	ChatStop Name = "chat-stop"
	// CloseDialog closes the dialog an element sits in once its htmx request
	// succeeds.
	CloseDialog Name = "close-dialog"
	// Copy puts data-copy-value, or the text of the element data-copy-from
	// names, on the clipboard, and marks the element data-copied for a moment.
	Copy Name = "copy"
	// HideSupportDebug hides the support debug readout.
	HideSupportDebug Name = "hide-support-debug"
	// HistoryBack goes back a page, or home when there is no page to go back to.
	HistoryBack Name = "history-back"
	// OpenCollapsible opens the collapsible an element sits in as its htmx
	// request starts, so what the answer swaps in there can be seen.
	OpenCollapsible Name = "open-collapsible"
	// PreserveSelection keeps an htmx answer from being swapped in while text
	// is selected inside the element.
	PreserveSelection Name = "preserve-selection"
	// PreventNativeSubmit keeps a form from submitting itself, for a form a
	// script sends.
	PreventNativeSubmit Name = "prevent-native-submit"
	// Reload reloads the page.
	Reload Name = "reload"
	// ReloadOnLabelChange draws the content again when a label change the
	// element posted shows on mail rows (uimail.LabelRowsChangedEvent).
	ReloadOnLabelChange Name = "reload-on-label-change"
	// SubmitOnEnter sends a prompt input's form on Enter in its field, unless
	// a modifier is held or an input method is committing text.
	SubmitOnEnter Name = "submit-on-enter"
	// WorkflowAnswer hands a workflow answer form's request to the thread
	// reader (gmSubmitWorkflowAnswer) as it starts.
	WorkflowAnswer Name = "workflow-answer"
)

// Names are the client actions, in the order Wire.ClientAction lists them.
var Names = []Name{
	CaretEnd,
	ChatDeleteCancel,
	ChatDeleteOpen,
	ChatDeleteSubmit,
	ChatStop,
	CloseDialog,
	Copy,
	HideSupportDebug,
	HistoryBack,
	OpenCollapsible,
	PreserveSelection,
	PreventNativeSubmit,
	Reload,
	ReloadOnLabelChange,
	SubmitOnEnter,
	WorkflowAnswer,
}

// Attributes declares names on an element.
func Attributes(names ...Name) templ.Attributes {
	values := make([]string, len(names))
	for i, name := range names {
		values[i] = string(name)
	}
	return templ.Attributes{Attribute: strings.Join(values, " ")}
}
