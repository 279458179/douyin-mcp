package humanizer

import (
	"math/rand"
	"time"
)

// RandomDelay returns a random duration between min and max milliseconds
func RandomDelay(minMs, maxMs int) time.Duration {
	if minMs >= maxMs {
		return time.Duration(minMs) * time.Millisecond
	}
	delta := rand.Intn(maxMs - minMs)
	return time.Duration(minMs + delta) * time.Millisecond
}

// AddJitter adds random jitter to coordinates for human-like clicking
func AddJitter(x, y float64) (float64, float64) {
	jitterX := rand.Float64() * 5 - 2.5 // -2.5 to 2.5
	jitterY := rand.Float64() * 5 - 2.5
	return x + jitterX, y + jitterY
}

// RandomSleep sleeps for random duration
func RandomSleep(minMs, maxMs int) {
	time.Sleep(RandomDelay(minMs, maxMs))
}

// RandomInt returns random int in range [min, max]
func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return min + rand.Intn(max - min)
}

// RandomFloat returns random float in range [min, max]
func RandomFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

// SimulateTypingDelay returns delays for typing simulation
func SimulateTypingDelay() time.Duration {
	// Human typing: 50-150ms per character
	return RandomDelay(50, 150)
}

// SimulateScrollDelay returns delays for scroll simulation
func SimulateScrollDelay() time.Duration {
	// Human scroll: 100-300ms between scroll events
	return RandomDelay(100, 300)
}

// SimulateMouseMoveDelay returns delays for mouse movement
func SimulateMouseMoveDelay() time.Duration {
	// Human mouse: 10-50ms per movement step
	return RandomDelay(10, 50)
}

// SimulateClickDelay returns delays for click simulation
func SimulateClickDelay() time.Duration {
	// Human click: 30-80ms between down and up
	return RandomDelay(30, 80)
}

// RandomString generates random alphanumeric string
func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}