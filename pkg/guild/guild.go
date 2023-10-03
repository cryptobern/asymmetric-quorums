// Package guild provides methods and types for managing so-called guilds - sets of wise
// processes which can, in conjunction, achieve progress.
package guild

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Guild is a set of wise processes which can, together, achieve progress.
type Guild struct {
	processes process.Set
}

// Find will find the maximal guild given the set of all processes, the set of
// faulty processes, and the asymmetric failprone system.
//
// The asymmetric failprone system must contain a failprone system for every process
// in the universe. The set of faulty processes must be a subset of the universe.
// If either of these two conditions is violated, this function may panic.
//
// The second return parameter indicates whether a guild was found. If so, the
// first is the found guild.
func Find(universe process.Set, faulty process.Set, asymmetricFailproneSystem system.Asymmetric) (*Guild, bool) {
	// Start with a candidate guild consisting only of correct processes
	guildCandidate := universe.Difference(&faulty)
	// And faulty processes are certainly not in the guild
	excluded := faulty

	for {
		// NewlyExcluded := {p \in G : Excluded \not \in F_i^*}
		newlyExcluded := process.NewSet()
		for _, process := range guildCandidate.Items() {
			failproneSystem := asymmetricFailproneSystem[process.ID()]
			// If process can't handle currently excluded processes not being
			// part of the guild, we'll have to exclude it as well.
			if !failproneSystem.CanHandle(&excluded) {
				newlyExcluded.Add(process)
			}
		}

		excluded = *excluded.Union(newlyExcluded)
		guildCandidate = guildCandidate.Difference(newlyExcluded)

		if newlyExcluded.IsEmpty() {
			// If no new ones were excluded, the system is stable
			// and the maximal guild has been found.
			break
		}
	}

	// No guild found
	if guildCandidate.IsEmpty() {
		return nil, false
	}

	guild := Guild{processes: *guildCandidate}
	return &guild, true
}
