package explicit

import (
	"testing"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNew(t *testing.T) {
	proc1 := process.TestProcess{ManualID: 1}
	proc2 := process.TestProcess{ManualID: 42}

	quo := New([]process.Process{&proc1, &proc2})

	p, ok := quo.processes[proc1.ManualID].(*process.TestProcess)
	if !ok || *p != proc1 {
		t.Errorf("Expected process at index %d to be %+v of type TestProcess, was %+v", proc1.ManualID, proc1, p)
	}

	p, ok = quo.processes[proc2.ManualID].(*process.TestProcess)
	if !ok || *p != proc2 {
		t.Errorf("Expected process at index %d to be %+v of type TestProcess, was %+v", proc2.ManualID, proc2, p)
	}
}

func TestIsFulfilled(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2, &proc3})

	// Subset of quorum
	if quo.IsFulfilled([]process.Process{&proc1, &proc2}) {
		t.Errorf("Expected subset of quorum not to be sufficient, but was")
	}

	// Subset of quorum with added unrelated processes
	if quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc4}) {
		t.Errorf("Expected subset of quorum not to be sufficient, but was")
	}

	// Equal to quorum
	if !quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc3}) {
		t.Errorf("Expected quorum set to be sufficient, but was not")
	}

	// Superset of quorum
	if !quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc3, &proc4}) {
		t.Errorf("Expected superset of quorum to be sufficient, but was not")
	}
}

func TestContains(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2, &proc3})

	for _, proc := range []process.Process{&proc1, &proc2, &proc3} {
		if !quo.Contains(proc) {
			t.Errorf("Expected process to be contained in quorum, but was not")
		}
	}

	if quo.Contains(&proc4) {
		t.Errorf("Expected process not to be contained in quorum, but was")
	}
}

func TestContainsAny(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2})

	if quo.ContainsAny([]process.Process{&proc3, &proc4}) {
		t.Errorf("Expected quorum not to contain any of these processes, but did")
	}

	if !quo.ContainsAny([]process.Process{&proc1, &proc3, &proc4}) {
		t.Errorf("Expected quorum to contain some of these processes, but did not")
	}

	if !quo.ContainsAny([]process.Process{&proc1, &proc2, &proc4}) {
		t.Errorf("Expected quorum to contain some of these processes, but did not")
	}
}
