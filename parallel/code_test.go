package parallel

import (
	"testing"
	"time"
)

func Test1(t *testing.T) {
	t.Parallel()

	time.Sleep(5 * time.Second)
}

func Test2(t *testing.T) {
	t.Parallel()

	time.Sleep(5 * time.Second)
}
