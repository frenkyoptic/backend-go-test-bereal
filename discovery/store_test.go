package discovery

import "testing"

func TestStore(t *testing.T) {
	t.Parallel()
	st := store{}
	posts := make([]*Post, 3*chunkSize)
	for seq := range posts {
		posts[seq] = &Post{}
		st.put(uint64(seq), posts[seq])
	}
	// get returns each post, and nil for a number that is not used.
	for seq := range posts {
		if st.get(uint64(seq)) != posts[seq] {
			t.Fatalf("get(%d) did not return the post", seq)
		}
	}
	if st.get(uint64(len(posts))) != nil || st.get(1<<40) != nil {
		t.Errorf("get returned a post for a number that is not used")
	}
	// remove deletes one post. The other posts of the chunk stay
	st.remove(5)
	st.remove(5) // the second remove changes nothing
	if st.get(5) != nil || st.get(4) != posts[4] || st.get(6) != posts[6] {
		t.Errorf("remove(5) did not delete only post 5")
	}
	// The store releases a chunk when all its posts are deleted
	for seq := chunkSize; seq < 2*chunkSize; seq++ {
		st.remove(uint64(seq))
	}
	if st.chunks[1] != nil {
		t.Errorf("the store did not release chunk 1")
	}
	if st.chunks[0] == nil || st.chunks[2] == nil {
		t.Errorf("the store released a chunk that has live posts")
	}
	if st.get(chunkSize) != nil {
		t.Errorf("get returned a post from a released chunk")
	}
	st.remove(chunkSize) // remove in a released chunk changes nothing
}

// TestStoreKeepsLastChunk checks that the store does not release the chunk that still gets new posts.
func TestStoreKeepsLastChunk(t *testing.T) {
	t.Parallel()
	var st store
	st.put(0, &Post{})
	st.remove(0)
	if st.chunks[0] == nil {
		t.Fatalf("the store released a chunk that is not full")
	}
	post := &Post{}
	st.put(1, post)
	if st.get(1) != post {
		t.Errorf("get(1) did not return the post")
	}
}
