// Package failprone handles abstractions of fail-prone sets of processes.
package failprone

import (
	"fmt"
	"hash"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Failprone is the interface implemented by any type of failprone set.
type Failprone interface {
	nested.Expandable

	fmt.Stringer
}

// Hasher hashes types implementing the `Failprone` interface
func Hasher(item Failprone, hashFn hash.Hash64) uint64 {
	return item.Hash(hashFn)
}

// QueryableFailprone is the interface implemented by those types of failprone sets
// which can be queried whether they are able to handle a set of faulty processes.
type QueryableFailprone interface {
	Failprone
	// CanHandle checks whether the failprone set can handle a set of
	// processes being faulty.
	//
	// A failprone set can handle a set of processes being faulty if the set of
	// faulty processes is a subset of the failprone set.
	CanHandle(*process.Set) bool
}
