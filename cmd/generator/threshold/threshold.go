// Package threshold provides a generator for threshold quorum systems.
package threshold

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

type selector struct {
	n         int
	AnyOf     int       `json:"select"`
	Processes []process `json:"out-of"`
}

type process struct {
	// optional fixed fixedIdentity.
	identity string
}

type Believer struct {
	Belief   selector `json:"QuorumSystem"`
	Identity process  `json:"PubKey"`
}

// Identity returns the process' identity.
func (p process) Identity() string {
	return p.identity
}

func (p process) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Identity())
}

func generateProcesses(n int, identities []string) []process {
	processes := make([]process, 0, n)

	if identities != nil && len(identities) < n {
		panic(fmt.Sprintf("Insufficient identities supplied. Got %d identities, but need to create %d processes", len(identities), n))
	}

	for idx := range n {
		var identity string
		if identities != nil {
			identity = identities[idx]
		} else {
			identity = strconv.Itoa(idx)
		}

		processes = append(processes, process{identity})
	}

	return processes
}

func TwoThirdsMajority(n int, identities []string) []Believer {
	processes := generateProcesses(n, identities)

	f := int(math.Ceil(float64(n)/3)) - 1
	anyOf := n - f

	sel := selector{n, anyOf, processes}
	out := make([]Believer, 0, n)
	for _, proc := range processes {
		out = append(out, Believer{Belief: sel, Identity: proc})
	}

	return out
}
