package q3checker

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

func TestCheck(t *testing.T) {
	p := processes(5)
	universe := *process.NewFrozenSet(p...)
	f1 := selector.NewExplicit(p[0], p[1])
	f2 := selector.NewExplicit(p[1], p[2], p[3])

	failproneSystem := system.NewExplicitSymmetricFromExplicitSet(selector.NewExplicitSet(f1, f2))

	assert.True(t, Check(universe, failproneSystem))
}

func TestCheckAllPossibleFailproneSetese(t *testing.T) {
	p := processes(4)
	universe := *process.NewFrozenSet(p...)

	assert.NotPanics(t, func() { CheckAllPossibleFailproneSets(universe) })
}

func processes(count int) []process.Process {
	processes := make([]process.Process, count)
	for i := 0; i < count; i++ {
		processes[i] = &process.TestProcess{ManualID: process.ID(i + 1)}
	}

	return processes
}
