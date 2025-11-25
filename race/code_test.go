package race

import (
	"sync"
	"testing"
)

func TestCounterRace(t *testing.T) {
	c := &Counter{}
	wg := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.Increment()
			}
		}()
	}

	wg.Wait()

	if c.Value != 100*1000 {
		t.Logf("Expected %d, got %d", 100*1000, c.Value)
	}
}
