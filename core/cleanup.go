package core

import (
	"sync"
	"time"
)

func Cleanup() int { return DB.Cleanup() }
func StartCleanup(interval time.Duration) func() {
	if interval <= 0 {
		interval = time.Second
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				DB.Cleanup()
			case <-stop:
				return
			}
		}
	}()
	return func() { once.Do(func() { close(stop) }); <-done }
}
