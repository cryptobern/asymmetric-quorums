package guild

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Overwhelming keeps track of sets of faulty processes which do not permit
// for a guild. It can answer, for any set of processes, whether these processes
// will not permit for a guild either.
//
// There will be no false positives. That is if the answer is that a set of processes
// does not permit for a guild, this is guaranteed to hold. There can however be false
// negatives. That is if the answer is that a guild might be possible, it is not
// guaranteed that one actually exists.
type Overwhelming struct {
	overwhelmingSets []process.Set
}

// NewOverwhelming instantiates a new instance of [Overwhelming].
func NewOverwhelming() *Overwhelming {
	return &Overwhelming{
		overwhelmingSets: make([]process.Set, 0),
	}
}

// PermitsGuild checks whether a given process set might allow for a guild.
//
// If the returned value is false, then the process set is guaranteed not to permit
// for a guild. If it is true, there is no guarantee of either outcome.
func (overwhelming *Overwhelming) PermitsGuild(processSet *process.Set) bool {
	for _, procSet := range overwhelming.overwhelmingSets {
		if procSet.IsSubsetOf(processSet) {
			return false
		}
	}

	return true
}

// Add adds a process set to the set of 'overwhelming' sets, i.e. to
// those which do not permit for any guild.
func (overwhelming *Overwhelming) Add(newProcessSet *process.Set) {
	idx := 0
	for idx < len(overwhelming.overwhelmingSets) {
		procSet := overwhelming.overwhelmingSets[idx]
		if newProcessSet.IsSubsetOf(&procSet) {
			oldLen := len(overwhelming.overwhelmingSets)
			// Get rid of the superset by copying all existing elements one to the left
			copy(overwhelming.overwhelmingSets[idx:oldLen-1], overwhelming.overwhelmingSets[idx+1:oldLen])
			// And then truncating the slice
			overwhelming.overwhelmingSets = overwhelming.overwhelmingSets[0 : oldLen-1]
			idx--
		}

		idx++
	}

	overwhelming.overwhelmingSets = append(overwhelming.overwhelmingSets, *newProcessSet)
}

// Size returns the size, as the number of sets, of the cache.
func (overwhelming *Overwhelming) Size() int {
	return len(overwhelming.overwhelmingSets)
}
