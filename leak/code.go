package leak

import "time"

func StartGoroutine() {
	go func() {
		time.Sleep(10 * time.Second)
	}()
}
