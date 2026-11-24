package discovery

import (
	"context"

	"github.com/BeReal-Candidates/backend-go-test/util"
)

type Service interface {
	AddPost(context.Context, *AddPost) (*Post, error)
	GetPosts(ctx context.Context, cursor string) (Page[*Post], error)
	DeletePost(ctx context.Context, postId string) (bool, error)
	Close()
}

type service struct {
	posts    []*Post
	pageSize uint
}

func NewService(pageSize uint) Service {
	return &service{
		//TODO: configurable capacity, for now we just use 10
		posts:    make([]*Post, 0, 10),
		pageSize: pageSize,
	}
}

func (s *service) AddPost(ctx context.Context, p *AddPost) (*Post, error) {

	//TODO ctx is not used, but it can be used to cancel the operation if needed
	id := util.MustGetNewID()
	post := &Post{
		ID:          id,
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
