package discovery

import (
	"errors"
	"fmt"
)

var ErrInvalidArgument = errors.New("invalid argument")

type Post struct {
	ID          string
	OwnerID     string
	FrontPicUrl string
	BackPicUrl  string
}

type AddPost struct {
	OwnerID     string
	FrontPicUrl string
	BackPicUrl  string
}

func (p *AddPost) Validate() error {
	switch {
	case p == nil:
		return fmt.Errorf("%w: post is required", ErrInvalidArgument)
	case p.OwnerID == "":
		return fmt.Errorf("%w: owner is required", ErrInvalidArgument)
	case p.FrontPicUrl == "":
		return fmt.Errorf("%w: front picture URL is required", ErrInvalidArgument)
	case p.BackPicUrl == "":
		return fmt.Errorf("%w: back picture URL is required", ErrInvalidArgument)
	default:
		return nil
	}
}

type Page[T any] struct {
	Data   []T
	Cursor string
}
