package main

import (
	"testing"
)

func Benchmark(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := Search("example")
		if err != nil {
			b.Fatal(err)
		}
	}
}
