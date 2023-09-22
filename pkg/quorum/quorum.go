// Package quorum handles quorum abstractions.
package quorum

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Quorum is the interface implemented by any type of quorum set.
type Quorum interface {
	// IsFulfilled checks whether the given list of processes fulfills the
	// requirements of the quorum.
	IsFulfilled(*process.Set) bool
	// Contains checks whether the given process is part of the quorum
	// definition.
	Contains(process.Process) bool
	// ContainsAny checks whether any of the given processes is
	// part of the quorum definition.
	ContainsAny(...process.Process) bool
}
