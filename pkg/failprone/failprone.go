// Package failprone handles abstractions of fail-prone sets of processes.
package failprone

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Failprone is the interface implemented by any type of failprone set.
type Failprone interface {
	// CanHandle checks whether the failprone set can handle a set of
	// processes being faulty.
	//
	// A failprone set can handle a set of processes being faulty if the set of
	// faulty processes is a subset of the failprone set.
	CanHandle(*process.Set) bool

	fmt.Stringer
}
