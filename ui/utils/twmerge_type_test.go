package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTwMergeType(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "later type replaces an earlier type", in: []string{"type-body-200", "type-title-300"}, out: "type-title-300"},
		{_name: "type replaces an earlier size", in: []string{"text-sm", "type-body-200"}, out: "type-body-200"},
		{_name: "type replaces an earlier weight", in: []string{"font-semibold", "type-body-200"}, out: "type-body-200"},
		{_name: "type replaces an earlier leading", in: []string{"leading-none", "type-title-200"}, out: "type-title-200"},
		{_name: "type replaces an earlier tracking", in: []string{"tracking-tight", "type-title-500-heavy"}, out: "type-title-500-heavy"},
		{_name: "type replaces every axis at once", in: []string{"text-xs font-medium leading-4 tracking-wide", "type-caption-100"}, out: "type-caption-100"},
		{_name: "a later weight overrides one axis", in: []string{"type-body-200", "font-semibold"}, out: "type-body-200 font-semibold"},
		{_name: "a later leading overrides one axis", in: []string{"type-body-200", "leading-none"}, out: "type-body-200 leading-none"},
		{_name: "a later size overrides one axis", in: []string{"type-body-200", "text-lg"}, out: "type-body-200 text-lg"},
		{_name: "type replaces an earlier family", in: []string{"font-mono", "type-body-200"}, out: "type-body-200"},
		{_name: "type replaces an earlier transform", in: []string{"uppercase", "type-body-200"}, out: "type-body-200"},
		{_name: "type replaces an earlier style", in: []string{"italic", "type-body-200"}, out: "type-body-200"},
		{_name: "a later family overrides one axis", in: []string{"type-body-200", "font-mono"}, out: "type-body-200 font-mono"},
		{_name: "a later transform overrides one axis", in: []string{"type-body-200", "uppercase"}, out: "type-body-200 uppercase"},
		{_name: "color is not an axis", in: []string{"text-muted-foreground", "type-caption-100"}, out: "text-muted-foreground type-caption-100"},
		{_name: "modifiers stay independent", in: []string{"type-body-300", "md:type-body-200"}, out: "type-body-300 md:type-body-200"},
		{_name: "a modified type replaces the same modified size", in: []string{"md:text-sm", "md:type-body-200"}, out: "md:type-body-200"},
		{_name: "a modified type leaves the bare size alone", in: []string{"text-base", "md:type-body-200"}, out: "text-base md:type-body-200"},
		{_name: "unrelated classes survive", in: []string{"flex gap-2", "type-body-200"}, out: "flex gap-2 type-body-200"},
		{_name: "type-bold survives after a type", in: []string{"type-body-200", "type-bold"}, out: "type-body-200 type-bold"},
		{_name: "a later type replaces type-bold", in: []string{"type-bold", "type-body-200"}, out: "type-body-200"},
		{_name: "type-bold replaces an earlier weight", in: []string{"font-semibold", "type-bold"}, out: "type-bold"},
		{_name: "a later weight replaces type-bold", in: []string{"type-bold", "font-semibold"}, out: "font-semibold"},
		{_name: "type-italic replaces an earlier style", in: []string{"italic", "type-italic"}, out: "type-italic"},
		{_name: "type-bold and type-italic do not conflict", in: []string{"type-bold", "type-italic"}, out: "type-bold type-italic"},
		{_name: "later type-bold wins", in: []string{"type-bold", "type-bold"}, out: "type-bold"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}
