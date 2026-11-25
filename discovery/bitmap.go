package discovery

import "math/bits"

// wordBits is the number of bits in one word.
const wordBits = 64

// word is 64 bits of the bitmap.
type word uint64

// below returns the bits of the word that are below the position bit.
func (w word) below(bit uint64) word {
	return w & (1<<bit - 1)
}

// highest returns the position of the highest 1 bit. The word must not be zero.
func (w word) highest() uint64 {
	return uint64(bits.Len64(uint64(w)) - 1)
}

// position splits the bit number n into the index of its word and the bit in that word.
func position(n uint64) (index, bit uint64) {
	return n / wordBits, n % wordBits
}

// TODO we can speed up by adding more levels, each level has one bit for each word of the level below.
// bitmap is a set of sequence numbers. It tells which posts are live.
// It has one bit for each sequence number: 1 when the post is live.
type bitmap struct {
	words []word
}

// set adds the sequence number n to the set.
func (b *bitmap) set(n uint64) {
	i, bit := position(n)
	for i >= uint64(len(b.words)) {
		b.words = append(b.words, 0)
	}
	b.words[i] |= 1 << bit
}

// clear removes the sequence number n from the set.
func (b *bitmap) clear(n uint64) {
	i, bit := position(n)
	if i < uint64(len(b.words)) {
		b.words[i] &^= 1 << bit
	}
}

// prev returns the largest sequence number in the set that is less than n.
func (b *bitmap) prev(n uint64) (uint64, bool) {
	if len(b.words) == 0 {
		return 0, false
	}
	i, bit := position(n)
	if last := uint64(len(b.words)) - 1; i > last {
		// n is after the end of the bitmap. Look at all bits of the last word.
		i, bit = last, wordBits
	}
	found := b.words[i].below(bit)
	// Go to the words before, one word in each step, until a word has a bit.
	for found == 0 {
		if i == 0 {
			return 0, false
		}
		i--
		found = b.words[i]
	}
	// The highest bit of the word is the nearest live post.
	return i*wordBits + found.highest(), true
}
