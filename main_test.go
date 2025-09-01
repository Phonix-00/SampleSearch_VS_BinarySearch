package main

import (
	"testing"
)

func BenchmarkBinarySearch(b *testing.B) {
	data := generateData(100_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		binarySearch(data, 999_999_999)
	}
}

func BenchmarkSampleSearchOrderList(b *testing.B) {
	data := generateData(100_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sampleSearchOrderList(data, 999_999_999)
	}
}

func BenchmarkSampleSearchDisorderList(b *testing.B) {
	data := generateData(100_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sampleSearchDisorderList(data, 999_999_999)
	}
}
