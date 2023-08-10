package quorum

import (
	"testing"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum/explicit"
)

func TestIsQuorum(t *testing.T) {
	system, quorums, processes := data()

	// q0, q1, q3, q4 do not form a quorum
	candidate := []process.Process{processes[0], processes[1], processes[3], processes[4]}
	if _, ok := system.IsQuorum(candidate); ok {
		t.Error("Expected processes not to be quorum of the system, but they were")
	}

	// q3, q4, q5 do form a quorum
	candidate = []process.Process{processes[3], processes[4], processes[5]}
	if quorum, ok := system.IsQuorum(candidate); !ok {
		t.Error("Expected processes to be a quorum of the system, but they were not")

		if *quorum != quorums[1] {
			t.Error("Got wrong quorum")
		}
	}

	// q0, q1, q2, q3, q4 do a quorum
	candidate = []process.Process{processes[0], processes[1], processes[2], processes[3], processes[4]}
	if quorum, ok := system.IsQuorum(candidate); !ok {
		t.Error("Expected processes to be a quorum of the system, but they were not")

		if *quorum != quorums[0] {
			t.Error("Got wrong quorum")
		}
	}
}

func TestIsKernel(t *testing.T) {
	system, _, processes := data()

	// q0, q3, q6 do form a kernel
	candidate := []process.Process{processes[0], processes[3], processes[6]}
	if !system.IsKernel(candidate) {
		t.Error("Expected processes to constitue a kernel of the system, but they did not")
	}

	// q0, q1, q2, q3, q6 do form a kernel
	candidate = []process.Process{processes[0], processes[1], processes[2], processes[3], processes[6]}
	if !system.IsKernel(candidate) {
		t.Error("Expected processes to constitue a kernel of the system, but they did not")
	}

	// q0, q1, q2, q3 do not form a kernel
	candidate = []process.Process{processes[0], processes[1], processes[2], processes[3]}
	if system.IsKernel(candidate) {
		t.Error("Expected processes to not constitue a kernel of the system, but they did")
	}
}

func data() (QuorumSystem, []Quorum, []process.Process) {
	processes := make([]process.Process, 0)
	for i := uint(0); i < 10; i += 1 {
		processes = append(processes, &process.TestProcess{Id_: i})
	}

	q1 := explicit.NewExplicit(processes[0:3])
	q2 := explicit.NewExplicit(processes[3:6])
	q3 := explicit.NewExplicit(processes[6:])
	quorums := []Quorum{&q1, &q2, &q3}

	system := QuorumSystem{Quorums: quorums}

	return system, quorums, processes
}
