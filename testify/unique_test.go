package testify

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetUniqueElements(t *testing.T) {

	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "repeatable elements",
			input: []string{"a", "b", "c", "a", "b", "a"},
			want:  []string{"a", "b", "c"},
		},

		{
			name:  "unique elements",
			input: []string{"a", "b", "c", "a", "b", "a"},
			want:  []string{"a", "b", "c"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := GetUniqueElements(tt.input)

		})
	}
}
