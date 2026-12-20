package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSeparatorAfter(t *testing.T) {
	tests := []struct {
		_name string
		i     int
		n     int
		out   string
	}{
		{_name: "first of three", i: 0, n: 3, out: ", "},
		{_name: "middle of three", i: 1, n: 3, out: ", "},
		{_name: "last of three", i: 2, n: 3, out: ""},
		{_name: "only one", i: 0, n: 1, out: ""},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out, SeparatorAfter(tt.i, tt.n, ", "))
		})
	}
}
