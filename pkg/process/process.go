package process

// Process defines the interface which has to be implemented by processes to
// work with objects implementing the Quorum interface.
type Process interface {
	Id() uint
}

// TestProcess is a minimal implementation of the Process interface. It's used
// within this project for unit tests.
type TestProcess struct {
	Id_ uint
}

func (p *TestProcess) Id() uint {
	return p.Id_
}
