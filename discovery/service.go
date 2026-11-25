package discovery

import (
	"context"
	"fmt"
	"sync"

	"github.com/BeReal-Candidates/backend-go-test/util"
)

type Service interface {
	AddPost(context.Context, *AddPost) (*Post, error)
	GetPosts(ctx context.Context, cursor string) (Page[*Post], error)
	DeletePost(ctx context.Context, postID string) (bool, error)
	SetRandomFunc(func() string)
	Close()
}

const initialCapacity = 10

type service struct {
	mu        sync.RWMutex
	posts     []*Post
	live      bitmap // the sequence numbers of the live posts
	next      uint64 // the next sequence number to issue
	pageSize  uint
	newRandom func() string // makes the random part of a post ID
}

// MustNewService creates new service instance
func MustNewService(pageSize uint) Service {
	newRandom, err := util.NewIDGenerator()
	if err != nil {
		panic(fmt.Sprintf("discovery: make ID generator for random part of postID: %v", err))
	}
	return &service{
		posts:     make([]*Post, 0, initialCapacity),
		pageSize:  pageSize,
		newRandom: newRandom,
	}
}

func (s *service) SetRandomFunc(fn func() string) {
	s.newRandom = fn
}

// AddPost adding post to the feed
func (s *service) AddPost(ctx context.Context, p *AddPost) (*Post, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	random := s.newRandom()
	post := &Post{
		OwnerID:     p.OwnerID,
		FrontPicUrl: p.FrontPicUrl,
		BackPicUrl:  p.BackPicUrl,
	}
	s.mu.Lock()
	post.ID = util.NewSeqID(s.next, random)
	s.posts = append(s.posts, post)
	s.live.set(s.next)
	s.next++
	s.mu.Unlock()
	return post, nil
}

// GetPosts Reading givenPosts from feed
func (s *service) GetPosts(ctx context.Context, cursor string) (Page[*Post], error) {
	if err := ctx.Err(); err != nil {
		return Page[*Post]{}, err
	}
	cursorSeq := uint64(0)
	if cursor != "" {
		seq, err := util.ParseSeq(cursor)
		if err != nil {
			return Page[*Post]{}, fmt.Errorf("%w: cursor: %v", ErrInvalidArgument, err)
		}
		cursorSeq = seq
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	start := applyCursor(cursor, s.next, cursorSeq)
	data := make([]*Post, 0, min(uint64(s.pageSize), start))
	// The bitmap gives the next older live post. It skips the deleted posts.
	for seq, ok := s.live.prev(start); ok && uint(len(data)) < s.pageSize; seq, ok = s.live.prev(seq) {
		data = append(data, s.posts[seq])
	}
	return Page[*Post]{
		Data:   data,
		Cursor: pageCursor(data),
	}, nil
}

func applyCursor(cursor string, next, seq uint64) uint64 {
	if cursor != "" && seq < next {
		return seq
	}
	return next
}

func pageCursor(data []*Post) string {
	if len(data) > 0 {
		return data[len(data)-1].ID
	}
	return ""
}

// DeletePost deleting post from feed
func (s *service) DeletePost(ctx context.Context, postID string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	seq, err := util.ParseSeq(postID)
	if err != nil {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if seq >= s.next {
		return false, nil
	}
	post := s.posts[seq]
	if post == nil || post.ID != postID {
		return false, nil
	}
	s.posts[seq] = nil
	s.live.clear(seq)
	return true, nil
}

func (s *service) Close() {}
