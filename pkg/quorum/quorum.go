// Package quorum handles quorum abstractions.
package quorum

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Quorum defines the interface implemented by any type of quorum object.
type Quorum interface {
	// IsFulfilled checks whether the given list of processes fulfills the
	// requirements of the quorum.
	IsFulfilled(*set.Set[process.Process]) bool
	// Contains checks whether the given process is part of the quorum
	// definition.
	Contains(process.Process) bool
	// ContainsAny checks whether any of the given processes is
	// part of the quorum definition.
	ContainsAny(...process.Process) bool
}
