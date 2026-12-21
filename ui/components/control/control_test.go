package control

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClaim(t *testing.T) {
	tests := []struct {
		_name string
		in    func(ctx context.Context) []*Field
		out   []bool
	}{
		{
			_name: "only the first control to claim a field gets it",
			in: func(ctx context.Context) []*Field {
				return []*Field{Claim(ctx), Claim(ctx)}
			},
			out: []bool{true, false},
		},
		{
			_name: "an owner gets its field back each time it asks, and no one else does",
			in: func(ctx context.Context) []*Field {
				return []*Field{ClaimAs(ctx, "cb-trigger"), ClaimAs(ctx, "cb-trigger"), ClaimAs(ctx, "other"), Claim(ctx)}
			},
			out: []bool{true, true, false, false},
		},
		{
			_name: "an anonymous claim is never handed back",
			in: func(ctx context.Context) []*Field {
				return []*Field{Claim(ctx), ClaimAs(ctx, "")}
			},
			out: []bool{true, false},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			f := &Field{ID: "f"}
			var got []bool
			for _, claimed := range tt.in(With(context.Background(), f)) {
				got = append(got, claimed == f)
			}
			assert.Equal(t, tt.out, got)
		})
	}
	t.Run("a control outside a field claims nothing", func(t *testing.T) {
		assert.Nil(t, ClaimAs(context.Background(), "cb-trigger"))
	})
}

func TestPeek(t *testing.T) {
	f := &Field{ID: "f"}
	ctx := With(context.Background(), f)
	assert.Equal(t, f, Peek(ctx), "peeking finds the field")
	assert.Equal(t, f, Claim(ctx), "and leaves it to claim")
	assert.Equal(t, f, Peek(ctx), "a claimed field can still be read")
	assert.Nil(t, Peek(context.Background()))
}

func TestRootOf(t *testing.T) {
	type out struct {
		id       string
		required bool
	}
	tests := []struct {
		_name string
		in    func(ctx context.Context) out
		out   out
	}{
		{
			_name: "a root takes the unclaimed field's id and required state",
			in: func(ctx context.Context) out {
				id, required := RootOf(ctx, "", "-select", false)
				return out{id, required}
			},
			out: out{"f-select", true},
		},
		{
			_name: "a root keeps its own id",
			in: func(ctx context.Context) out {
				id, required := RootOf(ctx, "own", "-select", false)
				return out{id, required}
			},
			out: out{"own", true},
		},
		{
			_name: "a second control in the field is on its own",
			in: func(ctx context.Context) out {
				Claim(ctx)
				id, required := RootOf(ctx, "", "-select", false)
				return out{id, required}
			},
			out: out{"", false},
		},
		{
			_name: "a root's own Required holds without the field",
			in: func(ctx context.Context) out {
				Claim(ctx)
				id, required := RootOf(ctx, "", "-select", true)
				return out{id, required}
			},
			out: out{"", true},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			ctx := With(context.Background(), &Field{ID: "f", Required: true})
			assert.Equal(t, tt.out, tt.in(ctx))
		})
	}
	t.Run("a root outside a field has only its own", func(t *testing.T) {
		id, required := RootOf(context.Background(), "", "-select", false)
		assert.Equal(t, "", id)
		assert.False(t, required)
	})
}
