package util

import (
	"github.com/jaevor/go-nanoid"
)

const idLength = 21

func NewIDGenerator() (func() string, error) {
	return nanoid.Standard(idLength)
}
