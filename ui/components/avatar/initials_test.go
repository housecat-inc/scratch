package avatar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitials(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		max   int
		out   string
	}{
		{_name: "first and last", in: "Noah Klink", max: 3, out: "NK"},
		{_name: "three parts", in: "Thomas George Smith", max: 3, out: "TGS"},
		{_name: "keeps the surname past max", in: "Anna Maria Luisa Rossi", max: 3, out: "AMR"},
		{_name: "lone name gives two letters", in: "Noah", max: 3, out: "No"},
		{_name: "honorific is ignored", in: "Dr. Jane Doe", max: 3, out: "JD"},
		{_name: "suffix is ignored", in: "John Smith Jr.", max: 3, out: "JS"},
		{_name: "particle in the middle is skipped", in: "Ludwig van Beethoven", max: 3, out: "LB"},
		{_name: "particle at the edge is kept", in: "van Halen", max: 3, out: "VH"},
		{_name: "quotes and brackets are stripped", in: `"Imogen" <Paws>`, max: 3, out: "IP"},
		{_name: "email splits its local part", in: "chris.klink@gmail.com", max: 3, out: "CK"},
		{_name: "email with one word", in: "noah@housecat.com", max: 3, out: "no"},
		{_name: "email with a plus tag", in: "ops+alerts@example.com", max: 3, out: "OA"},
		{_name: "accent travels with its letter", in: "Émile Zola", max: 3, out: "ÉZ"},
		{_name: "punctuation only", in: "...", max: 3, out: "."},
		{_name: "apostrophe in a lone name", in: "O'Brien", max: 3, out: "OB"},
		{_name: "dotted lone name", in: "A.J.", max: 3, out: "AJ"},
		{_name: "apostrophe in a lone email word", in: "o'brien@example.com", max: 3, out: "ob"},
		{_name: "separators only before the at", in: "+@example.com", max: 3, out: "?"},
		{_name: "unparsed header keeps its name", in: `"Noah Zoschke" <noah@x.com`, max: 3, out: "NZ"},
		{_name: "name with an address after it", in: "Noah Zoschke noah@x.com", max: 3, out: "NZ"},
		{_name: "nothing", in: "  ", max: 3, out: "?"},
		{_name: "max below one means three", in: "A B C D", max: 0, out: "ABD"},
		{_name: "max of two", in: "A B C D", max: 2, out: "AD"},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out, Initials(tt.in, tt.max))
		})
	}
}

func TestFirstLetter(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		out   string
	}{
		{_name: "plain", in: "noah", out: "N"},
		{_name: "leading punctuation", in: "'Brien", out: "B"},
		{_name: "accent", in: "émile", out: "É"},
		{_name: "nothing", in: "...", out: ""},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out, FirstLetter(tt.in))
		})
	}
}
