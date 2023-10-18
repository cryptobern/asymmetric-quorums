package set

import (
	"math/rand"
	"testing"
)

func BenchmarkMapUnion(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements.
	items := 1000
	outOf := 10000
	s1 := mapSetOfSize(items, outOf)
	s2 := mapSetOfSize(items, outOf)
	b.ReportMetric(float64(items), "items/op")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Union(s2)
	}
}

func BenchmarkMapDifference(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := mapSetOfSize(items, outOf)
	s2 := mapSetOfSize(items, outOf)
	b.ReportMetric(float64(items), "items/op")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Difference(s2)
	}
}

func BenchmarkMapIntersection(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := mapSetOfSize(items, outOf)
	s2 := mapSetOfSize(items, outOf)
	b.ReportMetric(float64(items), "items/op")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Intersection(s2)
	}
}

func BenchmarkMapIsSubsetOf(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := mapSetOfSize(items, outOf)
	s2 := mapSetOfSize(items, outOf)
	b.ReportMetric(float64(items), "items/op")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.IsSubsetOf(s2)
	}
}

func mapSetOfSize(size int, upper int) *MapSet[int] {
	set := NewMapSet[int]()

	// Might result in a slightly smaller set due to collisions,
	// but fairly unlikely on a 64 bit platform with 'normal' set
	// sizes.
	for i := 0; i < size; i++ {
		set.Add(rand.Intn(upper))
	}

	return set
}
