package explicit

import (
	"testing"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
)

type TestProcess struct {
	id uint
}

func (p *TestProcess) Id() uint {
	return p.id
}

func TestNewExplicit(t *testing.T) {
	proc1 := TestProcess{1}
	proc2 := TestProcess{42}

	quo := NewExplicit([]quorum.Process{&proc1, &proc2})

	p, ok := quo.processes[proc1.id].(*TestProcess)
	if !ok || *p != proc1 {
		t.Errorf("Expected process at index %d to be %+v of type TestProcess, was %+v", proc1.id, proc1, p)
	}

	p, ok = quo.processes[proc2.id].(*TestProcess)
	if !ok || *p != proc2 {
		t.Errorf("Expected process at index %d to be %+v of type TestProcess, was %+v", proc2.id, proc2, p)
	}
}

func TestIsFulfilled(t *testing.T) {
	proc1, proc2, proc3, proc4 := TestProcess{1}, TestProcess{2}, TestProcess{3}, TestProcess{4}
	quo := NewExplicit([]quorum.Process{&proc1, &proc2, &proc3})

	// Subset of quorum
	if quo.IsFulfilled([]quorum.Process{&proc1, &proc2}) {
		t.Errorf("Expected subset of quorum not to be sufficient, but was")
	}

	// Subset of quorum with added unrelated processes
	if quo.IsFulfilled([]quorum.Process{&proc1, &proc2, &proc4}) {
		t.Errorf("Expected subset of quorum not to be sufficient, but was")
	}

	// Equal to quorum
	if !quo.IsFulfilled([]quorum.Process{&proc1, &proc2, &proc3}) {
		t.Errorf("Expected quorum set to be sufficient, but was not")
	}

	// Superset of quorum
	if !quo.IsFulfilled([]quorum.Process{&proc1, &proc2, &proc3, &proc4}) {
		t.Errorf("Expected superset of quorum to be sufficient, but was not")
	}
}

func TestContains(t *testing.T) {
	proc1, proc2, proc3, proc4 := TestProcess{1}, TestProcess{2}, TestProcess{3}, TestProcess{4}
	quo := NewExplicit([]quorum.Process{&proc1, &proc2, &proc3})

	for _, proc := range []quorum.Process{&proc1, &proc2, &proc3} {
		if !quo.Contains(proc) {
			t.Errorf("Expected process to be contained in quorum, but was not")
		}
	}

	if quo.Contains(&proc4) {
		t.Errorf("Expected process not to be contained in quorum, but was")
	}
}

func TestContainsAny(t *testing.T) {
	proc1, proc2, proc3, proc4 := TestProcess{1}, TestProcess{2}, TestProcess{3}, TestProcess{4}
	quo := NewExplicit([]quorum.Process{&proc1, &proc2})

	if quo.ContainsAny([]quorum.Process{&proc3, &proc4}) {
		t.Errorf("Expected quorum not to contain any of these processes, but did")
	}

	if !quo.ContainsAny([]quorum.Process{&proc1, &proc3, &proc4}) {
		t.Errorf("Expected quorum to contain some of these processes, but did not")
	}

	if !quo.ContainsAny([]quorum.Process{&proc1, &proc2, &proc4}) {
		t.Errorf("Expected quorum to contain some of these processes, but did not")
	}
}
