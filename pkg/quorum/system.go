package quorum

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// QuorumSystem is a set of quorums, with methods to interact with all of them.
type QuorumSystem struct {
	Quorums []Quorum
}

// IsQuorum checks whether the given list of processes constitutues a quorum of
// the quorum system.
//
// If the set of processes match multiple quorums of the system, no guarantee
// is made about which one is returned.
//
// The second parameter indicates whether this is the case. If it is true, the
// first parameter is the matching quorum.
func (system *QuorumSystem) IsQuorum(processes []process.Process) (*Quorum, bool) {
	for _, quorum := range system.Quorums {
		if quorum.IsFulfilled(processes) {
			return &quorum, true
		}
	}

	return nil, false
}

// IsKernel checks whether the given list of processes constitutes a kernel of
// the quorum system.
//
// A set of processes is a kernel of a quorum system if, for every quorum of
// the system, there is a process in the list which is part of that quorum.
func (system *QuorumSystem) IsKernel(processes []process.Process) bool {
	for _, quorum := range system.Quorums {
		if !quorum.ContainsAny(processes) {
			return false
		}
	}
	return true
}
