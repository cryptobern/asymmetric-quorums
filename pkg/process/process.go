// Package process provides types and methods for handling processes of a distributed system.
package process

// Process defines the interface which has to be implemented by processes to
// work with objects implementing the Quorum interface.
type Process interface {
	ID() uint
}

// TestProcess is a minimal implementation of the Process interface. It's used
// within this project for unit tests.
type TestProcess struct {
	ManualID uint
}

// ID returns a unique ID of a process.
func (p *TestProcess) ID() uint {
	return p.ManualID
}
