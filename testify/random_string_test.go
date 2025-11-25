package testify

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomString(t *testing.T) {
	tests := []struct {
		name string
		len  int
	}{
		{"negative", -4},
		{"zero", 0},
		{"one", 1},
		{"positive", 10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			actual := GenerateRandomString(test.len)

			assert.Len(t, actual, max(test.len, 0))
			const wrongSymbols = " .,:;()[]{}"
			for _, wrongSymbol := range wrongSymbols {
				assert.NotContains(t, actual, wrongSymbol)
			}
		})
	}
}
