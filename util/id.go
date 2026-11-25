package util

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/jaevor/go-nanoid"
)

const (
	idLength = 21
	seqLen   = 16
)

func NewIDGenerator() (func() string, error) {
	return nanoid.Standard(idLength)
}

// NewSeqID makes an ID: sequence number in hex + random part
func NewSeqID(seq uint64, random string) string {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], seq)
	var b [seqLen]byte
	hex.Encode(b[:], raw[:])
	return string(b[:]) + random
}

// ParseSeq reads the sequence number from an ID
func ParseSeq(id string) (uint64, error) {
	if len(id) < seqLen {
		return 0, fmt.Errorf("ID %q is too short", id)
	}
	seq, err := strconv.ParseUint(id[:seqLen], 16, 64)
	if err != nil {
		return 0, fmt.Errorf("ID %q has no sequence number", id)
	}
	return seq, nil
}
