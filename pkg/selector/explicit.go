package selector

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// Explicit is a predicate which enforces a set of processes to be present.
type Explicit struct {
	processes *process.Set
}

// IsSatisfied returns true if the input set is a superset of the required
// processes.
func (explicit *Explicit) IsSatisfied(processes *process.Set) bool {
	return explicit.processes.IsSubsetOf(processes)
}
