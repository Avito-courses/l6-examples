package flaky

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxValueKey(t *testing.T) {
	m := map[string]int{
		"apple":  3,
		"banana": 5,
		"cherry": 5,
	}

	key := MaxValueKey(m)

	assert.Equal(t, "banana", key)
}
