package prices

import (
	"errors"
	"testing"
)

// Table-driven test: the usual Go style. Each row is one case; t.Run gives each a name.
func TestCheapestWindow(t *testing.T) {
	tests := []struct {
		name      string
		prices    []int64
		size      int
		wantStart int
		wantSum   int64
		wantOK    bool
	}{
		{"single cheapest", []int64{5, 1, 7}, 1, 1, 1, true},
		{"window of two", []int64{9, 2, 3, 8, 1, 1}, 2, 4, 2, true},
		{"tie keeps earliest", []int64{1, 1, 5, 1, 1}, 2, 0, 2, true},
		{"negative prices", []int64{3, -5, -2, 4}, 2, 1, -7, true},
		{"whole slice", []int64{4, 6}, 2, 0, 10, true},
		{"too few prices", []int64{4}, 2, 0, 0, false},
		{"empty", nil, 1, 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, sum, ok, err := CheapestWindow(tt.prices, tt.size)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if start != tt.wantStart || sum != tt.wantSum || ok != tt.wantOK {
				t.Errorf("got (%d, %d, %v), want (%d, %d, %v)", start, sum, ok, tt.wantStart, tt.wantSum, tt.wantOK)
			}
		})
	}
}

func TestCheapestWindowRejectsBadSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		if _, _, _, err := CheapestWindow([]int64{1, 2}, size); !errors.Is(err, ErrBadSize) {
			t.Errorf("size %d: got %v, want ErrBadSize", size, err)
		}
	}
}

// The sliding window must agree with the obvious O(n*size) version on many inputs.
func TestCheapestWindowMatchesBruteForce(t *testing.T) {
	prices := []int64{50, 12, -3, 40, 40, 7, 7, 7, 90, -10, 0, 33}
	for size := 1; size <= len(prices); size++ {
		bestStart, bestSum := 0, int64(1<<62)
		for s := 0; s+size <= len(prices); s++ {
			var sum int64
			for _, p := range prices[s : s+size] {
				sum += p
			}
			if sum < bestSum {
				bestStart, bestSum = s, sum
			}
		}
		start, sum, _, _ := CheapestWindow(prices, size)
		if start != bestStart || sum != bestSum {
			t.Errorf("size %d: got (%d, %d), brute force (%d, %d)", size, start, sum, bestStart, bestSum)
		}
	}
}
