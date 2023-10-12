// Package failprone handles abstractions of fail-prone sets of processes.
package failprone

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Failprone is the interface implemented by any type of failprone set.
type Failprone interface {
	// Expand expands a failprone set into a failprone system consisting of
	// exclusively explicit sets.
	//
	// An explicit failprone set `A` is trivially expanded into the system `{A}`.
	// A threshold failprone set `\Theta^n_k A` is expanded into the system
	// `{A_1, A_2, \ldots, A_{\binom{n}{k}}}` consisting of all the possible
	// subsets of `A` with cardinality `k`.
	//
	// Due to import cycles the returned value is not an actual system, but a set
	// of explict sets.
	Expand() *explicit.Set

	fmt.Stringer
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
