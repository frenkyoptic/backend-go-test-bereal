package util

import (
	"math"
	"testing"
)

func BenchmarkIDGenerator(b *testing.B) {
	newID, err := NewIDGenerator()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = newID()
	}
}

func BenchmarkIDGeneratorParallel(b *testing.B) {
	newID, err := NewIDGenerator()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = newID()
		}
	})
}

func BenchmarkNewIDGenerator(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewIDGenerator(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestNewSeqID(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		seq    uint64
		random string
		wantID string
	}{
		"zero":       {seq: 0, random: "abc", wantID: "0000000000000000abc"},
		"small":      {seq: 11, random: "abc", wantID: "000000000000000babc"},
		"two digits": {seq: 255, random: "abc", wantID: "00000000000000ffabc"},
		"maximum":    {seq: math.MaxUint64, random: "abc", wantID: "ffffffffffffffffabc"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := NewSeqID(tc.seq, tc.random); got != tc.wantID {
				t.Errorf("got: %q, wantID: %q", got, tc.wantID)
			}
		})
	}
}

func TestParseSeq(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		givenID string
		wantSeq uint64
		wantErr bool
	}{
		"zero":         {givenID: "0000000000000000abc", wantSeq: 0},
		"small":        {givenID: "000000000000000babc", wantSeq: 11},
		"maximum":      {givenID: "ffffffffffffffffabc", wantSeq: math.MaxUint64},
		"no random":    {givenID: "0000000000000001", wantSeq: 1},
		"empty":        {givenID: "", wantErr: true},
		"too short":    {givenID: "000000000000001", wantErr: true},
		"not a number": {givenID: "rH5Jxgzpi5CwHIvwATMTd", wantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseSeq(tc.givenID)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error: %v, wantErr: %v", err, tc.wantErr)
			}
			if got != tc.wantSeq {
				t.Errorf("got: %d, wantID: %d", got, tc.wantSeq)
			}
		})
	}
}
