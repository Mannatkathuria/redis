package core

import (
	"sync"
	"time"
)

// Cleanup removes expired keys from the database.
func Cleanup() int {
	return DB.Cleanup()
}

// StartCleanup periodically removes expired keys.
// It returns a function that stops the cleanup goroutine.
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
				removed := Cleanup()

				if removed > 0 {
					// Optional: log cleanup statistics here.
				}

			case <-stop:
				return
			}
		}
	}()

	return func() {
		once.Do(func() {
			close(stop)
		})

		<-done
	}
}
