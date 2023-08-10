package explicit

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"

// Explicit defines a quorum as an explicit set of processes.
type Explicit struct {
	processes map[uint]quorum.Process
}

func NewExplicit(processes []quorum.Process) Explicit {
	lookup := make(map[uint]quorum.Process)
	for _, proc := range processes {
		lookup[proc.Id()] = proc
	}

	return Explicit{lookup}
}

func (quorum *Explicit) IsFulfilled(processes []quorum.Process) bool {
	found := make(map[uint]bool)
	for id := range quorum.processes {
		found[id] = false
	}

	for _, proc := range processes {
		if quorum.Contains(proc) {
			found[proc.Id()] = true
		}
	}

	for _, success := range found {
		if !success {
			return false
		}
	}
	return true
}

func (quorum *Explicit) Contains(process quorum.Process) bool {
	_, ok := quorum.processes[process.Id()]
	return ok
}

func (quorum *Explicit) ContainsAny(processes []quorum.Process) bool {
	for _, proc := range processes {
		if _, ok := quorum.processes[proc.Id()]; ok {
			return ok
		}
	}

	return false
}
