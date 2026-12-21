package uikit

import (
	"bytes"
	"context"
	"html"
	"io"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/a-h/templ"
	nethtml "golang.org/x/net/html"
)

type LinkAttributes func(string) map[string]string

var textURL = regexp.MustCompile("(?i)\\b(?:https?://|www\\.)[^\\s<>\"'`]+")

func LinkedText(text string, attributes LinkAttributes) templ.Component {
	var out strings.Builder
	offset := 0
	for _, match := range textURL.FindAllStringIndex(text, -1) {
		label := strings.TrimRight(text[match[0]:match[1]], ".,!?;:")
		for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}, {"{", "}"}} {
			for strings.HasSuffix(label, pair[1]) && strings.Count(label, pair[1]) > strings.Count(label, pair[0]) {
				label = strings.TrimRight(strings.TrimSuffix(label, pair[1]), ".,!?;:")
			}
		}
		href := label
		if strings.HasPrefix(strings.ToLower(href), "www.") {
			href = "https://" + href
		}
		u, err := url.Parse(href)
		if err != nil || u.Hostname() == "" {
			continue
		}
		out.WriteString(html.EscapeString(text[offset:match[0]]))
		out.WriteString(`<a href="` + html.EscapeString(href) + `">` + html.EscapeString(label) + `</a>`)
		offset = match[0] + len(label)
	}
	out.WriteString(html.EscapeString(text[offset:]))
	return linkedHTML([]byte(out.String()), attributes)
}

// linkedHTML renders source with attributes added to each link. A link given
// an hx- attribute also gets hx-nonce, the response's CSP nonce read from the
// render's context, as utils.HxNonce gives a template's htmx elements.
func linkedHTML(source []byte, attributes LinkAttributes) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := w.Write(linkAttributes(source, attributes, templ.GetNonce(ctx)))
		return err
	})
}

func linkAttributes(source []byte, attributes LinkAttributes, nonce string) []byte {
	if attributes == nil {
		return source
	}
	var out bytes.Buffer
	tokenizer := nethtml.NewTokenizer(bytes.NewReader(source))
	for {
		kind := tokenizer.Next()
		if kind == nethtml.ErrorToken {
			if tokenizer.Err() != io.EOF {
				return source
			}
			return out.Bytes()
		}
		raw := append([]byte(nil), tokenizer.Raw()...)
		if kind != nethtml.StartTagToken {
			out.Write(raw)
			continue
		}
		token := tokenizer.Token()
		if token.Data != "a" {
			out.Write(raw)
			continue
		}
		href := ""
		for _, attr := range token.Attr {
			if attr.Key == "href" {
				href = attr.Val
				break
			}
		}
		if href == "" {
			out.Write(raw)
			continue
		}
		updates := attributes(href)
		for key := range updates {
			if nonce != "" && strings.HasPrefix(key, "hx-") {
				updates = maps.Clone(updates)
				updates["hx-nonce"] = nonce
				break
			}
		}
		keys := make([]string, 0, len(updates))
		for key := range updates {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			token.Attr = slices.DeleteFunc(token.Attr, func(attr nethtml.Attribute) bool { return attr.Key == key })
			token.Attr = append(token.Attr, nethtml.Attribute{Key: key, Val: updates[key]})
		}
		out.WriteString(token.String())
	}
}
