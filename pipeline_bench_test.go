package main

import "testing"

var benchPaths = []string{
	"images/image1.jpeg",
	"images/image2.jpeg",
	"images/image3.jpeg",
	"images/image4.jpeg",
}

func BenchmarkSequential(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RunSequential(benchPaths)
	}
}

func BenchmarkConcurrent(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RunConcurrent(benchPaths)
	}
}
