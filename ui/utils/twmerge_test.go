package utils

import (
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// What the config controls is which classes survive, so that is what most of
// these assert, comparing sorted lists; TestTwMergeKeepsWrittenOrder holds the
// order they come out in.
func sorted(classes string) string {
	fields := strings.Fields(classes)
	sort.Strings(fields)
	return strings.Join(fields, " ")
}

func TestTwMergeSquircle(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "squircle replaces a preceding rounded", in: []string{"rounded-lg", "squircle-md"}, out: "squircle-md"},
		{_name: "rounded replaces a preceding squircle", in: []string{"squircle-md", "rounded-lg"}, out: "rounded-lg"},
		{_name: "squircle replaces a per-corner rounded", in: []string{"rounded-tl-lg", "squircle-md"}, out: "squircle-md"},
		{_name: "later squircle wins", in: []string{"squircle-sm", "squircle-lg"}, out: "squircle-lg"},
		{_name: "arbitrary squircle wins", in: []string{"squircle-lg", "squircle-[16px]"}, out: "squircle-[16px]"},
		{_name: "amt survives after the radius", in: []string{"squircle-lg", "squircle-amt-3"}, out: "squircle-lg squircle-amt-3"},
		{_name: "later amt wins", in: []string{"squircle-amt-2", "squircle-amt-[3.5]"}, out: "squircle-amt-[3.5]"},
		{_name: "squircle leaves unrelated classes alone", in: []string{"bg-primary", "squircle-md"}, out: "bg-primary squircle-md"},
		{_name: "modifiers stay independent", in: []string{"rounded-lg", "hover:squircle-md"}, out: "hover:squircle-md rounded-lg"},
		{_name: "opposite sides do not conflict", in: []string{"squircle-t-md", "squircle-b-lg"}, out: "squircle-t-md squircle-b-lg"},
		{_name: "a side replaces its own corner", in: []string{"squircle-tl-lg", "squircle-t-md"}, out: "squircle-t-md"},
		{_name: "a side leaves another side's corner alone", in: []string{"squircle-bl-lg", "squircle-t-md"}, out: "squircle-bl-lg squircle-t-md"},
		{_name: "all corners replaces a side", in: []string{"squircle-t-md", "squircle-md"}, out: "squircle-md"},
		{_name: "a corner replaces the matching rounded corner", in: []string{"rounded-tl-lg", "squircle-tl-md"}, out: "squircle-tl-md"},
		{_name: "amt survives before the radius", in: []string{"squircle-amt-3", "squircle-lg"}, out: "squircle-amt-3 squircle-lg"},
		{_name: "squircle-full resolves against rounded", in: []string{"squircle-full", "rounded-none"}, out: "rounded-none"},
		{_name: "rounded still resolves against itself", in: []string{"rounded-sm", "rounded-lg"}, out: "rounded-lg"},
		{_name: "pill replaces a preceding squircle", in: []string{"squircle-full", "squircle-pill"}, out: "squircle-pill"},
		{_name: "squircle replaces a preceding pill", in: []string{"squircle-pill", "squircle-lg"}, out: "squircle-lg"},
		{_name: "pill replaces a preceding side", in: []string{"squircle-t-md", "squircle-pill"}, out: "squircle-pill"},
		{_name: "rounded replaces a preceding pill", in: []string{"squircle-pill", "rounded-md"}, out: "rounded-md"},
		{_name: "pill max survives its shape", in: []string{"squircle-pill", "squircle-pill-max-[calc(var(--spacing-pill)/2)]"}, out: "squircle-pill squircle-pill-max-[calc(var(--spacing-pill)/2)]"},
		{_name: "later pill max wins", in: []string{"squircle-pill-max-lg", "squircle-pill-max-[26px]"}, out: "squircle-pill-max-[26px]"},
		{_name: "pill max can be removed", in: []string{"squircle-pill-max-[26px]", "squircle-pill-max-none"}, out: "squircle-pill-max-none"},
		{_name: "responsive pill max stays independent", in: []string{"squircle-pill-max-lg", "docked:squircle-pill-max-none"}, out: "squircle-pill-max-lg docked:squircle-pill-max-none"},
		{_name: "pill arc setback survives after the pill", in: []string{"squircle-pill", "squircle-pill-arc-setback-3"}, out: "squircle-pill squircle-pill-arc-setback-3"},
		{_name: "pill edge setback survives after the pill", in: []string{"squircle-pill", "squircle-pill-edge-setback-[1.5]"}, out: "squircle-pill squircle-pill-edge-setback-[1.5]"},
		{_name: "continuity survives after the pill", in: []string{"squircle-pill", "squircle-pill-g2"}, out: "squircle-pill squircle-pill-g2"},
		{_name: "later pill arc setback wins", in: []string{"squircle-pill-arc-setback-2", "squircle-pill-arc-setback-3"}, out: "squircle-pill-arc-setback-3"},
		{_name: "later pill edge setback wins", in: []string{"squircle-pill-edge-setback-1", "squircle-pill-edge-setback-[0.75]"}, out: "squircle-pill-edge-setback-[0.75]"},
		{_name: "pill setbacks stay independent", in: []string{"squircle-pill-arc-setback-45", "squircle-pill-edge-setback-[0.75]"}, out: "squircle-pill-arc-setback-45 squircle-pill-edge-setback-[0.75]"},
		{_name: "pill side survives its shape", in: []string{"squircle-pill", "squircle-pill-t"}, out: "squircle-pill squircle-pill-t"},
		{_name: "later pill side wins", in: []string{"squircle-pill-l", "squircle-pill-e"}, out: "squircle-pill-e"},
		{_name: "later continuity wins", in: []string{"squircle-pill-g3", "squircle-pill-g2"}, out: "squircle-pill-g2"},
		{_name: "pill arc setback and squircle amt are separate", in: []string{"squircle-amt-1", "squircle-pill-arc-setback-3"}, out: "squircle-amt-1 squircle-pill-arc-setback-3"},
		{_name: "squircle replaces a pill side", in: []string{"squircle-pill-t", "squircle-lg"}, out: "squircle-lg"},
		{_name: "rounded replaces a pill side", in: []string{"squircle-pill-t", "rounded-lg"}, out: "rounded-lg"},
		{_name: "pill preserves its preceding side", in: []string{"squircle-pill-t", "squircle-pill"}, out: "squircle-pill-t squircle-pill"},
		{_name: "pill replaces rounded corners", in: []string{"rounded-tl-lg", "rounded-br-sm", "squircle-pill"}, out: "squircle-pill"},
		{_name: "changing shape preserves pill knobs", in: []string{"squircle-pill", "squircle-pill-arc-setback-3", "squircle-lg"}, out: "squircle-pill-arc-setback-3 squircle-lg"},
		{_name: "unknown pill utilities do not replace the shape", in: []string{"squircle-pill", "squircle-pill-custom"}, out: "squircle-pill squircle-pill-custom"},
		{_name: "unknown pill utilities are not squircle radii", in: []string{"squircle-lg", "squircle-pill-custom"}, out: "squircle-lg squircle-pill-custom"},
		{_name: "a prefixed shape replaces only its own pill side", in: []string{"squircle-pill-t", "hover:squircle-pill-b", "hover:rounded-lg"}, out: "squircle-pill-t hover:rounded-lg"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}

// Button paints its shadow from a variable, so a caller's shadow utility has
// to replace that class the way it would replace shadow-xs.
func TestTwMergeVariableShadow(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "a named shadow replaces a variable shadow", in: []string{"shadow-(--button-shadow)", "shadow-md"}, out: "shadow-md"},
		{_name: "shadow-none replaces a bracketed variable shadow", in: []string{"shadow-[var(--button-shadow)]", "shadow-none"}, out: "shadow-none"},
		{_name: "a bracketed variable with a fallback is a shadow too", in: []string{"shadow-(--button-shadow)", "shadow-[var(--x,0_0_#0000)]"}, out: "shadow-[var(--x,0_0_#0000)]"},
		{_name: "a variable shadow replaces a named one", in: []string{"shadow-xs", "shadow-(--button-shadow)"}, out: "shadow-(--button-shadow)"},
		{_name: "a variable shadow is not a shadow colour", in: []string{"shadow-(--button-shadow)", "shadow-red-500"}, out: "shadow-(--button-shadow) shadow-red-500"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}

// A button-size-* or button-variant-* in a Button's Class replaces the one
// its props render, the way a caller's h-10 replaces the size's height, and
// one under a prefix sits beside it, the way docked:h-10 would.
func TestTwMergeButtonGroups(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "a later variant replaces an earlier one", in: []string{"button-variant-default", "button-variant-outline"}, out: "button-variant-outline"},
		{_name: "a later size replaces an earlier one", in: []string{"button-size-default", "button-size-sm"}, out: "button-size-sm"},
		{_name: "a prefixed size sits beside the bare one", in: []string{"button-size-sm", "docked:button-size-default"}, out: "button-size-sm docked:button-size-default"},
		{_name: "a prefixed variant sits beside the bare one", in: []string{"button-variant-outline", "docked:button-variant-default"}, out: "button-variant-outline docked:button-variant-default"},
		{_name: "a later variant under the same prefix replaces an earlier one", in: []string{"docked:button-variant-default", "docked:button-variant-link"}, out: "docked:button-variant-link"},
		{_name: "size and variant are separate groups", in: []string{"button-size-sm", "button-variant-outline"}, out: "button-size-sm button-variant-outline"},
		{_name: "a variant leaves a background colour alone", in: []string{"bg-primary", "button-variant-outline"}, out: "bg-primary button-variant-outline"},
		{_name: "a background colour leaves a variant alone", in: []string{"button-variant-outline", "bg-teal-600"}, out: "bg-teal-600 button-variant-outline"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}

// The house idiom is TwMerge paired with If or IfElse, and If returns the zero
// value -- an empty string -- when its condition is false. TwMerge tolerating
// empty arguments is therefore what makes that idiom work, so it is pinned here
// rather than left to chance.
func TestTwMergeEmptyArguments(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "skips empty strings", in: []string{"", "bg-primary", ""}, out: "bg-primary"},
		{_name: "a false If contributes nothing", in: []string{"flex", If(false, "w-full"), "p-2"}, out: "flex p-2"},
		{_name: "a true If contributes its class", in: []string{"flex", If(true, "w-full"), "p-2"}, out: "flex w-full p-2"},
		{_name: "IfElse contributes its alternative", in: []string{"flex", IfElse(false, "w-full", "w-auto")}, out: "flex w-auto"},
		{_name: "an empty argument does not defeat conflict resolution", in: []string{"p-2", "", "p-4"}, out: "p-4"},
		{_name: "no input is the empty string", in: []string{}, out: ""},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(sorted(tt.out), sorted(TwMerge(tt.in...)))
		})
	}
}

func TestTwMergeConcurrentUse(t *testing.T) {
	a := assert.New(t)
	merge := newTwMerge()
	start := make(chan struct{})
	var workers sync.WaitGroup
	for range 32 {
		workers.Go(func() {
			<-start
			for range 100 {
				a.Equal("squircle-md", merge("rounded-lg", "squircle-md"))
				a.Equal("p-4", merge("p-2", "p-4"))
			}
		})
	}
	close(start)
	workers.Wait()
}

// TestTwMergeKeepsWrittenOrder holds that TwMerge returns the classes it keeps
// in the order they were written. tailwind-merge-go emits them in a Go map's
// order, which changes from process to process, so markup and the tests that
// read it changed from run to run.
func TestTwMergeKeepsWrittenOrder(t *testing.T) {
	tests := []struct {
		_name string
		in    []string
		out   string
	}{
		{_name: "no conflicts", in: []string{"mt-1 list-none"}, out: "mt-1 list-none"},
		{_name: "no conflicts, the other way", in: []string{"list-none mt-1"}, out: "list-none mt-1"},
		{_name: "a later class wins, in its place", in: []string{"px-2 py-1 px-4"}, out: "py-1 px-4"},
		{_name: "across arguments", in: []string{"flex items-center p-2", "gap-2 p-4"}, out: "flex items-center gap-2 p-4"},
		{_name: "plain classes keep their place", in: []string{"mail-shell relative custom", "flex"}, out: "mail-shell relative custom flex"},
		{_name: "a repeated class sits at its last place", in: []string{"p-2 m-1 p-2"}, out: "m-1 p-2"},
		{_name: "variants", in: []string{"hover:bg-muted text-sm docked:px-2 hover:bg-accent"}, out: "text-sm docked:px-2 hover:bg-accent"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.out, TwMerge(tt.in...))
		})
	}
}
