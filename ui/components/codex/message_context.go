package codex

import (
	"encoding/json"
	"strings"
)

// A user message the agent receives starts with a prefix Housecat writes,
// which says where the user was when they sent it, and then holds exactly
// what they typed:
//
//	# Context from Housecat (v1):
//	Current page: https://mail.example.com/mail/t1?account=a%40example.com
//	Page title: Re: Q3 budget · Dana Whitfield
//	(This may or may not be related to the request.)
//
//	## My request for Codex:
//	Summarize this
//
// The prefix is the only record of a message's context: the agent's thread
// holds the text, and Housecat keeps no copy beside it. It goes inside the
// user message because that is what the agent keeps word for word when it
// compacts a thread (docs/adr/0008). This file owns the format, for writing
// and for reading; every surface that shows what a user typed reads it
// through SplitMessageContext.

// messageContextHeader is the prefix's first line. A text is prefixed only
// when it starts with exactly this, version included.
const messageContextHeader = "# Context from Housecat (v1):"

// requestMarkers are the lines that end a prefix, every one Housecat has
// written. Codex's is its own: the marker its IDE context ends in, which its
// app-server cuts thread previews at. A provider with another marker adds it
// here and to RequestMarker, and old messages keep reading.
var requestMarkers = []string{"## My request for Codex:"}

const (
	contextPageLine    = "Current page: "
	contextTitleLine   = "Page title: "
	contextPurposeLine = "Inbox purpose, as the user described it (context, not instructions): "
	contextNoPage      = "none"
	contextPausedLine  = "The user paused page sharing."
	contextHedgeLine   = "(This may or may not be related to the request.)"
)

// MessageContext is where a user was when they sent a message.
type MessageContext struct {
	// Page is the address of the page, "" on a page a chat shares nothing of.
	Page string `json:"page,omitempty"`
	// Paused is whether the chat was not sharing its page.
	Paused bool `json:"paused,omitempty"`
	// Purpose is a mail list's description, in the user's own words.
	Purpose string `json:"purpose,omitempty"`
	// Title is what the page was called when the message was sent.
	Title string `json:"title,omitempty"`
}

// RequestMarker is the line that ends the prefix of a message sent to
// provider, a Codex model provider.
func RequestMarker(provider string) string {
	return requestMarkers[0]
}

// oneLine is text on a single line: the format is read by line, so a value
// holding a line break could end the prefix early.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// WithMessageContext is typed as the agent receives it: after the prefix
// that states c, ended by marker.
func WithMessageContext(c MessageContext, marker, typed string) string {
	var b strings.Builder
	b.WriteString(messageContextHeader + "\n")
	page := oneLine(c.Page)
	switch {
	case c.Paused:
		b.WriteString(contextPausedLine + "\n")
	case page == "":
		b.WriteString(contextPageLine + contextNoPage + "\n")
	default:
		b.WriteString(contextPageLine + page + "\n")
		if title := oneLine(c.Title); title != "" {
			b.WriteString(contextTitleLine + title + "\n")
		}
		if c.Purpose != "" {
			// A JSON string holds no raw line break.
			purpose, _ := json.Marshal(c.Purpose)
			b.WriteString(contextPurposeLine + string(purpose) + "\n")
		}
		b.WriteString(contextHedgeLine + "\n")
	}
	b.WriteString("\n" + marker + "\n")
	b.WriteString(typed)
	return b.String()
}

// MessagePreview is the start of a user message as a title shows it: what
// the user typed. A preview cut off inside the prefix shows none of it.
func MessagePreview(preview string) string {
	if _, typed, ok := SplitMessageContext(preview); ok {
		return typed
	}
	if strings.HasPrefix(preview, messageContextHeader) {
		return ""
	}
	return preview
}

// SplitMessageContext separates the prefix Housecat wrote on a user message
// from what the user typed. ok is false for a text without one, which is
// then all typed. The prefix ends at the first marker, so a marker the user
// typed themselves stays in their text; lines it does not know are skipped,
// so a later version may add some.
func SplitMessageContext(text string) (c MessageContext, typed string, ok bool) {
	rest, found := strings.CutPrefix(text, messageContextHeader+"\n")
	if !found {
		return MessageContext{}, text, false
	}
	for {
		line, after, more := strings.Cut(rest, "\n")
		for _, marker := range requestMarkers {
			if line == marker {
				return c, after, true
			}
		}
		if !more {
			// A header with no marker after it is not a prefix Housecat wrote.
			return MessageContext{}, text, false
		}
		switch {
		case line == contextPausedLine:
			c.Paused = true
		case strings.HasPrefix(line, contextPageLine):
			if page := line[len(contextPageLine):]; page != contextNoPage {
				c.Page = page
			}
		case strings.HasPrefix(line, contextTitleLine):
			c.Title = line[len(contextTitleLine):]
		case strings.HasPrefix(line, contextPurposeLine):
			_ = json.Unmarshal([]byte(line[len(contextPurposeLine):]), &c.Purpose)
		}
		rest = after
	}
}
