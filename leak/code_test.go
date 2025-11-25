package leak

import (
	"testing"

	"go.uber.org/goleak"
)

func TestGoroutineLeak(t *testing.T) {
	defer goleak.VerifyNone(t)

	t.Skip()

	StartGoroutine()
}
