package b3checker

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// trackMetrics specifies whether the cache will keep track of metrics such as its hit ratio.
const trackMetrics = true

// CacheMetrics is metrics tracked by the [Overwhelming] cache structure.
type CacheMetrics struct {
	// Queries is the total number of sets for which it was queried
	Queries int
	// Hits is the total number of sets for which there was a cache hit,
	// that is for which [PermitsGuild] returned false.
	Hits int
}

// HitRatio returns the cache's hit ratio, that is the ratio of requests which
// produced a cache hit versus total requests.
func (metrics CacheMetrics) HitRatio() float64 {
	return float64(metrics.Hits) / float64(metrics.Queries)
}

// CoverCache keeps track of failprone sets which did not manage to span the universe
// during a B3 check.
//
// That is, if a failprone set `a` from a failprone system `A` is part of the cache, this
// means that there did not exist another `a' \in A`, `b \in B`, `b' \in B`, such that
// The union of `a` and `b`, unified with the intersection of `a'` and `b`', covered the
// universe.
//
// There will be no false positives. That is if the answer is that a set of processes
// did not manage to span the universe, this is guaranteed to hold. There can however be false
// negatives. That is if the answer is that a set of processes might manage to span the universe,
// this is not guaranteed to happen.
type CoverCache struct {
	sets    []process.Set
	Metrics CacheMetrics
}

// NewCoverCache instantiates a new instance of [CoverCache].
func NewCoverCache() *CoverCache {
	return &CoverCache{
		sets:    make([]process.Set, 0),
		Metrics: CacheMetrics{},
	}
}

// MightSpan checks whether a given process set might span the universe.
//
// If the returned value is false, then the process set is guaranteed not to span
// the universe. If it is true, there is no guarantee of either outcome.
func (cache *CoverCache) MightSpan(query *process.Set) bool {
	if trackMetrics {
		cache.Metrics.Queries++
	}

	for _, setInCache := range cache.sets {
		// If any superset of the queried process set did not manage to span
		// the universe, certainly this set won't manage to either.
		if query.IsSubsetOf(&setInCache) {
			cache.Metrics.Hits++
			return false
		}
	}

	return true
}

// Add adds a process set to the set of cached sets, i.e. to
// those which do not manage to span the universe.
func (cache *CoverCache) Add(newProcessSet *process.Set) {
	idx := 0
	for idx < len(cache.sets) {
		setInCache := cache.sets[idx]
		if setInCache.IsSubsetOf(newProcessSet) {
			// If the set we are adding is a superset of an existing 
			// set in the cache, get rid of the old one.
			oldLen := len(cache.sets)
			// Get rid of the subset by copying all existing elements one to the left
			copy(cache.sets[idx:oldLen-1], cache.sets[idx+1:oldLen])
			// And then truncating the slice
			cache.sets = cache.sets[0 : oldLen-1]
			idx--
		}

		idx++
	}

	cache.sets = append(cache.sets, *newProcessSet)
}

// Size returns the size, as the number of sets, of the cache.
func (cache *CoverCache) Size() int {
	return len(cache.sets)
}
