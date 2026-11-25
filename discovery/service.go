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
	s.next++
	s.posts = append(s.posts, post)
	s.mu.Unlock()
	return post, nil
}

// GetPosts Reading givenPosts from feed
func (s *service) GetPosts(ctx context.Context, cursor string) (Page[*Post], error) {
	if err := ctx.Err(); err != nil {
		return Page[*Post]{}, err
	}
	var cursorSeq uint64
	if cursor != "" {
		seq, err := util.ParseSeq(cursor)
		if err != nil {
			return Page[*Post]{}, fmt.Errorf("%w: cursor: %v", ErrInvalidArgument, err)
		}
		cursorSeq = seq
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	// The page holds givenPosts with a sequence number less than start.
	start := s.next
	if cursor != "" && cursorSeq < s.next {
		start = cursorSeq
	}
	// The position of a post in the slice is its sequence number.
	data := make([]*Post, 0, min(uint64(s.pageSize), start))
	for seq := start; seq > 0 && uint(len(data)) < s.pageSize; seq-- {
		if post := s.posts[seq-1]; post != nil {
			data = append(data, post)
		}
	}
	page := Page[*Post]{Data: data}
	if len(data) > 0 {
		page.Cursor = data[len(data)-1].ID
	}
	return page, nil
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
	return true, nil
}

func (s *service) Close() {}
