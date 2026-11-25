package discovery

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbdiscovery "github.com/BeReal-Candidates/backend-go-test/protob/discovery/v1"
)

type Server struct {
	service Service
}

func NewServer(service Service) *Server {
	return &Server{
		service: service,
	}
}

func (s *Server) AddPost(ctx context.Context, req *pbdiscovery.AddPostRequest) (*pbdiscovery.AddPostResponse, error) {
	if req.GetPost() == nil {
		return nil, status.Error(codes.InvalidArgument, "post is required")
	}
	post, err := s.service.AddPost(ctx, &AddPost{
		OwnerID:     req.Post.Owner,
		FrontPicUrl: req.Post.FrontPicUrl,
		BackPicUrl:  req.Post.BackPicUrl,
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &pbdiscovery.AddPostResponse{
		Success: true,
		Post:    toProto(post),
	}, nil
}

func (s *Server) GetPosts(ctx context.Context, req *pbdiscovery.GetPostsRequest) (*pbdiscovery.GetPostsResponse, error) {
	page, err := s.service.GetPosts(ctx, req.GetCursor())
	if err != nil {
		return nil, toStatus(err)
	}
	data := make([]*pbdiscovery.Post, len(page.Data))
	for i, post := range page.Data {
		data[i] = toProto(post)
	}
	return &pbdiscovery.GetPostsResponse{
		Success: true,
		Cursor:  page.Cursor,
		Data:    data,
	}, nil
}

func (s *Server) DeletePost(ctx context.Context, req *pbdiscovery.DeletePostRequest) (*pbdiscovery.DeletePostResponse, error) {
	success, err := s.service.DeletePost(ctx, req.GetPostId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &pbdiscovery.DeletePostResponse{Success: success}, nil
}

func (s *Server) Close() {
	s.service.Close()
}

func toProto(post *Post) *pbdiscovery.Post {
	return &pbdiscovery.Post{
		Id:          post.ID,
		Owner:       post.OwnerID,
		FrontPicUrl: post.FrontPicUrl,
		BackPicUrl:  post.BackPicUrl,
	}
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
