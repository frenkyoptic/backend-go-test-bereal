package discovery

import (
	"math"
	"testing"
)

func TestBitmapPrev(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		set   []uint64 // the numbers in the set
		clear []uint64 // the numbers that the test removes after that
		n     uint64   // request: the position
		want  uint64
	}{
		"empty bitmap":                  {n: 10, want: math.MaxUint64},
		"position 0":                    {set: []uint64{0}, n: 0, want: math.MaxUint64},
		"the number below":              {set: []uint64{0, 1, 2}, n: 2, want: 1},
		"the position is not in result": {set: []uint64{5}, n: 5, want: math.MaxUint64},
		"position after the last bit":   {set: []uint64{5}, n: 1000000, want: 5},
		"skip in one word":              {set: []uint64{3, 60}, n: 60, want: 3},
		"last bit of a word":            {set: []uint64{63}, n: 64, want: 63},
		"first bit of a word":           {set: []uint64{64}, n: 65, want: 64},
		"skip to the word before":       {set: []uint64{10, 64}, n: 64, want: 10},
		"skip many words":               {set: []uint64{10, 4000}, n: 4000, want: 10},
		"cleared number":                {set: []uint64{1, 2, 3}, clear: []uint64{2}, n: 3, want: 1},
		"all cleared":                   {set: []uint64{1, 100}, clear: []uint64{1, 100}, n: 500, want: math.MaxUint64},
		"clear a number not in the set": {set: []uint64{1}, clear: []uint64{2, 99999}, n: 10, want: 1},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var b bitmap
			for _, n := range tc.set {
				b.set(n)
			}
			for _, n := range tc.clear {
				b.clear(n)
			}
			got, ok := b.prev(tc.n)
			if !ok {
				got = math.MaxUint64
			}
			if got != tc.want {
				t.Errorf("prev(%d) = %d, want: %d", tc.n, got, tc.want)
			}
		})
	}
}
