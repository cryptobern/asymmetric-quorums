// Package guild provides methods and types for managing so-called guilds - sets of wise
// processes which can, in conjunction, achieve progress.
package guild

import (
	"encoding/binary"
	"hash"
	"hash/fnv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Guild is a set of wise processes which can, together, achieve progress.
type Guild struct {
	processes process.Set
}

// Set is a set of guilds.
type Set = set.Generic[Guild]

// NewSet initializes a new `Set`.
func NewSet(guilds ...Guild) *Set {
	return set.NewGeneric(Hasher, guilds...)
}

// Hasher hashes guilds.
func Hasher(item Guild, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.GuildDomainSeparation

	processesHash := process.SetHasher(item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[1:9], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// ContainsGuild checks whether the `candidate` set of processes contains a
// guild in some execution.
//
// Two values are returned. The first indicates whether the candidate set does
// contain a guild in some execution, the second is the maximal guild it might
// be in any execution.
func ContainsGuild(asymmetricQuorumSystem quorum.AsymmetricSystem, candidate process.Set) (bool, *process.Set) {
	guild := candidate.Clone()

	for {
		toRemove := process.NewSet()

		for _, proc := range guild.Items() {
			symmetricSystem := asymmetricQuorumSystem[proc.ID()]

			if _, ok := symmetricSystem.IsQuorum(*guild); !ok {
				// This process isn't satisfied by the candidate guild, so will be evicted
				toRemove.Add(proc)
			}
		}

		guild.InplaceDifference(toRemove)

		if toRemove.IsEmpty() {
			// If we didn't remove any processes this iteration, the guild candidate
			// is stable, and thus a guild.
			break
		}
	}

	return !guild.IsEmpty(), guild
}

// Find will find the maximal guild given the set of all processes, the set of
// faulty processes, and the asymmetric failprone system.
//
// The asymmetric failprone system must contain a failprone system for every process
// in the universe. The set of faulty processes must be a subset of the universe.
// If either of these two conditions is violated, this function may panic.
//
// If the returned guild is empty then this indicates that no guild could be found.
func Find(universe process.Set, faulty process.Set, asymmetricFailproneSystem system.ExplicitAsymmetric) Guild {
	// Start with a candidate guild consisting only of correct processes
	guildCandidate := universe.Difference(&faulty)
	// And faulty processes are certainly not in the guild
	excluded := faulty

	// Set of processes which will be newly excluded in each iteration.
	// Allocated once to save on allocations.
	newlyExcluded := process.NewSet()

	for {
		newlyExcluded.Unfreeze()
		newlyExcluded.Wipe()
		// NewlyExcluded := {p \in G : Excluded \not \in F_i^*}
		for _, processID := range guildCandidate.ItemIDs() {
			failproneSystem := asymmetricFailproneSystem[processID]
			// If process can't handle currently excluded processes not being
			// part of the guild, we'll have to exclude it as well.
			if !failproneSystem.CanHandle(&excluded) {
				newlyExcluded.AddIDs(processID)
			}
		}
		newlyExcluded.Freeze()

		excluded = *excluded.Union(newlyExcluded)

		guildCandidate.InplaceDifference(newlyExcluded)

		if newlyExcluded.IsEmpty() {
			// If no new ones were excluded, the system is stable
			// and the maximal guild has been found.
			break
		}
	}

	guild := Guild{processes: *guildCandidate}
	return guild
}

// FindToleratedSystem constructs the tolerated system, given the set of all
// processes and the asymmetric failprone system.
//
// The asymmetric failprone system must contain a failprone system for every process
// in the universe. If this condition is violated, this function may panic.
func FindToleratedSystem(universe process.Set, asymmetricFailproneSystem system.ExplicitAsymmetric) *set.Generic[process.Set] {
	toleratedSystem := set.NewGeneric[process.Set](process.SetHasher)

	//count := 0
	// skipped := 0
	// total := int(math.Pow(2, float64(universe.Size())))

	// Rather than walking over the whole universe, we use a tree-based representation
	// where we can discard whole subtrees if they are of no interest.
	// Important: This relies on process IDs being consecutive in the range 1...n.
	n := uint(universe.Size())
	processor := func(faultyProcesses *process.Set, _ uint) bool {
		//if count%100_000 == 0 {
		//	// 	remaining := total - count - skipped
		//	// 	skipRatio := int(math.Round(100 * float64(skipped) / float64(total)))
		//	// 	doneRatio := int(math.Round(100 * float64(count+skipped) / float64(total)))
		//	log.Printf("Iteration %d", count)
		//	// 	log.Printf("\tSkipped: %d (%d%%)", skipped, skipRatio)
		//	// 	log.Printf("\tRemaining: %d (%d%%)", remaining, doneRatio)
		//}

		//count++
		guild := Find(universe, *faultyProcesses, asymmetricFailproneSystem)

		if guild.processes.IsEmpty() {
			// skipped += int(2*math.Pow(2, float64(n-depth))) - 2
			// We failed to find a guild for this set of faulty processes.
			// Skip the whole subtree below here.
			return false
		}

		toleratedSet := universe.Difference(&guild.processes)
		toleratedSystem.Add(*toleratedSet)

		// We found a guild. Walk the subtree further down.
		return true

	}

	process.WalkPowersetTree(n, processor)

	if toleratedSystem.IsEmpty() {
		toleratedSystem.Add(*process.NewFrozenSet())
	}

	//acc := int(math.Round(100 * float64(cacheHit) / float64(count)))
	//log.Printf("Cache efficiency: %d/%d hits, %d%%", cacheHit, count, acc)

	return toleratedSystem
}

// ReduceToMaximalSubsets reduces a set of process subsets to only the maximal subsets thereof.
func ReduceToMaximalSubsets(setSystem *set.Generic[process.Set]) *set.Generic[process.Set] {
	out := set.NewGeneric[process.Set](process.SetHasher)

	// O(n^2) approach where we just compare every set to every other.
	sets := setSystem.ItemSlice()
	for i := 0; i < len(sets); i++ {
		wasSubset := false
		for j := 0; j < len(sets); j++ {
			if i == j {
				// A set is a subset of itself, but we don't want to discard it for that :)
				continue
			}
			// Need to start at 0 (rather than i), as is-subset-of is not transitive, so we must compare every set with every set!
			if sets[i].IsSubsetOf(&sets[j]) {
				wasSubset = true
				break
			}
		}

		if !wasSubset {
			// Seems sets[i] was not a subset of any other set, so we'll keep it
			out.Add(sets[i])
		}
	}
	return out
}
