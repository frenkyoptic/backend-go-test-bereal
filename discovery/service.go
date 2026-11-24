package discovery

import (
	"context"
	"fmt"

	"github.com/BeReal-Candidates/backend-go-test/util"
)

type Service interface {
	AddPost(context.Context, *AddPost) (*Post, error)
	GetPosts(ctx context.Context, cursor string) (Page[*Post], error)
	DeletePost(ctx context.Context, postId string) (bool, error)
	Close()
}

const initialCapacity = 10

type service struct {
	posts    []*Post
	pageSize uint
	newID    func() string
}

func MustNewService(pageSize uint) Service {
	newID, err := util.NewIDGenerator()
	if err != nil {
		panic(fmt.Sprintf("discovery: make ID generator: %v", err))
	}
	return &service{
		posts:    make([]*Post, 0, initialCapacity),
		pageSize: pageSize,
		newID:    newID,
	}
}

func (s *service) AddPost(ctx context.Context, p *AddPost) (*Post, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}

	//TODO ctx is not used, but it can be used to cancel the operation if needed
	post := &Post{
		ID:          s.newID(),
		OwnerID:     p.OwnerID,
		FrontPicUrl: p.FrontPicUrl,
		BackPicUrl:  p.BackPicUrl,
	}
	s.posts = append(s.posts, post)
	return post, nil
}

// TODO: implement it!
func (s *service) GetPosts(ctx context.Context, cursor string) (Page[*Post], error) {
	return Page[*Post]{
		Data:   s.posts,
		Cursor: s.posts[len(s.posts)-1].ID,
	}, nil
}

// TODO: implement it!
func (s *service) DeletePost(ctx context.Context, postId string) (bool, error) {
	return false, nil
}

func (s *service) Close() {}
