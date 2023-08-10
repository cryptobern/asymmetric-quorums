package quorum

// Process defines the interface which has to be implemented by processes to
// work with objects implementing the Quorum interface.
type Process interface {
	Id() uint
}

// testProcess is a minimal implementation of the Process interface. It's used
// within this project for unit tests.
type TestProcess struct {
	Id_ uint
}

func (p *TestProcess) Id() uint {
	return p.Id_
}

// Quorum defines the interface implemented by any type of quorum object.
type Quorum interface {
	// IsFulfilled checks whether the given list of processes fulfills the
	// requirements of the quorum.
	IsFulfilled([]Process) bool
	// Contains checks whether the given process is part of the quorum
	// definition.
	Contains(Process) bool
	// ContainsAny checks whether any of the processes in the given list is
	// part of the quorum definition.
	ContainsAny([]Process) bool
}
