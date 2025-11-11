package selector

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// Threshold is a predicate which enforces some number of processes to be
// present.
type Threshold struct {
	anyOf     int
	processes *process.Set
}

// NewThreshold creates a new threshold selector.
func NewThreshold(anyOf int, processes ...process.Process) Threshold {
	return Threshold{anyOf, process.NewFrozenSet(processes...)}
}

// IsSatisfied returns true if the input set intersects the selector's set in
// at least the required amount of processes.
func (threshold *Threshold) IsSatisfied(processes *process.Set) bool {
	intersection := threshold.processes.Intersection(processes)
	return intersection.Size() >= threshold.anyOf
}
