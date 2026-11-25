package discovery

// chunkSize is the number of slots in one chunk
const chunkSize = 1024

type chunk struct {
	posts [chunkSize]*Post // a slot is nil when it has no post
	used  int              // the number of slots that got a post
	live  int              // the number of slots that hold a post now
}

// store holds the posts. The sequence number of a post gives its chunk and its slot.
type store struct {
	chunks []*chunk
}

// location splits a sequence number into the index of its chunk and the slot in that chunk
func location(seq uint64) (index, slot uint64) {
	return seq / chunkSize, seq % chunkSize
}

// put stores the post with the sequence number
func (st *store) put(seq uint64, post *Post) {
	i, slot := location(seq)
	if i == uint64(len(st.chunks)) {
		st.chunks = append(st.chunks, new(chunk))
	}
	c := st.chunks[i]
	c.posts[slot] = post
	c.used++
	c.live++
}

// get returns the post with the sequence number
func (st *store) get(seq uint64) *Post {
	i, slot := location(seq)
	if i >= uint64(len(st.chunks)) || st.chunks[i] == nil {
		return nil
	}
	return st.chunks[i].posts[slot]
}

// remove deletes the post with the sequence number
func (st *store) remove(seq uint64) {
	i, slot := location(seq)
	if i >= uint64(len(st.chunks)) || st.chunks[i] == nil {
		return
	}
	c := st.chunks[i]
	if c.posts[slot] == nil {
		return
	}
	c.posts[slot] = nil
	c.live--
	// A full chunk gets no new posts. When it also has no live posts, release it
	if c.live == 0 && c.used == chunkSize {
		st.chunks[i] = nil
	}
}
