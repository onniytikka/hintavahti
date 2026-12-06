package prices

import "errors"

// ErrBadSize means the window size was zero or negative.
var ErrBadSize = errors.New("window size must be positive")

// CheapestWindow finds the cheapest run of `size` consecutive prices.
//
// It returns the start index and the sum of the window (in hundredths); the caller
// divides by size for the average. ok is false when there are fewer than size prices.
//
// Sliding window, O(n): each step adds the price entering the window and subtracts the
// one leaving it, instead of summing every window from scratch (O(n*size)). On a tie the
// earliest window wins, because only a strictly smaller sum replaces the best one.
func CheapestWindow(prices []int64, size int) (start int, sum int64, ok bool, err error) {
	if size <= 0 {
		return 0, 0, false, ErrBadSize
	}
	if len(prices) < size {
		return 0, 0, false, nil
	}

	var window int64
	for _, p := range prices[:size] {
		window += p
	}
	best, bestStart := window, 0
	for i := size; i < len(prices); i++ {
		window += prices[i] - prices[i-size]
		if window < best {
			best, bestStart = window, i-size+1
		}
	}
	return bestStart, best, true, nil
}
