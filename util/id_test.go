package util

import "testing"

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
