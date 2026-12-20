package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTwMergeTextTrim(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "cap-trim survives beside text colour", in: []string{"text-muted-foreground", "cap-trim"}, out: "text-muted-foreground cap-trim"},
		{_name: "cap-trim leaves padding and margin alone", in: []string{"py-2 mt-1", "cap-trim"}, out: "py-2 mt-1 cap-trim"},
		{_name: "later cap-trim wins", in: []string{"cap-trim", "cap-trim"}, out: "cap-trim"},
		{_name: "modifiers stay independent", in: []string{"truncate-inline", "md:cap-trim"}, out: "truncate-inline md:cap-trim"},
		{_name: "truncate-inline survives beside cap-trim and a type", in: []string{"cap-trim", "truncate-inline", "type-body-200"}, out: "cap-trim truncate-inline type-body-200"},
		{_name: "truncate-inline replaces truncate", in: []string{"truncate", "truncate-inline"}, out: "truncate-inline"},
		{_name: "truncate replaces truncate-inline", in: []string{"truncate-inline", "truncate"}, out: "truncate"},
		{_name: "truncate-inline replaces its parts", in: []string{"overflow-hidden overflow-x-auto text-clip whitespace-normal", "truncate-inline"}, out: "truncate-inline"},
		{_name: "a later part replaces truncate-inline", in: []string{"truncate-inline", "whitespace-normal"}, out: "whitespace-normal"},
		{_name: "a later overflow-x replaces truncate-inline", in: []string{"truncate-inline", "overflow-x-auto"}, out: "overflow-x-auto"},
		{_name: "truncate-inline leaves overflow-y alone", in: []string{"overflow-y-auto", "truncate-inline"}, out: "overflow-y-auto truncate-inline"},
		{_name: "modified truncate-inline stays independent", in: []string{"truncate", "md:truncate-inline"}, out: "truncate md:truncate-inline"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}
