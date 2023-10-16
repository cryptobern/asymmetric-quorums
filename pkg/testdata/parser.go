package testdata

import (
	"encoding/json"
	"fmt"
	"os"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Data is a collection of named test vectors.
type Data map[string]Vector

// Vector is a single test vector.
type Vector struct {
	B3              bool
	FailproneSystem map[string][][]parser.Identity `json:"asymmetric_failprone_system"`
	ToleratedSystem [][]int                        `json:"tolerated_system"`
	Universe        []int
	ProcessIDMap    parser.ProcessIdentityMap `json:"process_id_map"`
}

func (vector *Vector) NativeUniverse() process.Set {
	out := make([]process.Process, len(vector.Universe))

	for idx, id := range vector.Universe {
		proc := process.TestProcess{ManualID: process.ID(id)}
		out[idx] = &proc
	}

	return *process.NewSet(out...)
}

func (vector *Vector) NativeFailproneSystem(lookup parser.ProcessIdentityMap) {
	out := make(system.ExplicitAsymmetric)

	for processID, parsedAsymSystem := range vector.FailproneSystem {
		fmt.Printf("Process ID %s => System %+v\n", processID, parsedAsymSystem)
		_ = parsedAsymSystem
	}

	_ = out
}

func (vector *Vector) NativeToleratedSystem() set.Set[process.Set] {
	out := set.New[process.Set](set.Hasher[process.Process])

	for _, processes := range vector.ToleratedSystem {
		processSet := process.NewSet()

		for _, processID := range processes {
			process := process.TestProcess{ManualID: process.ID(processID)}
			processSet.Add(&process)
		}

		out.Add(*processSet)
	}

	return *out
}

// Parse parses a JSON file containing test vectors.
func Parse(file string) (Data, error) {
	var data Data

	reader, err := os.Open(file)
	if err != nil {
		return data, err
	}

	decoder := json.NewDecoder(reader)
	err = decoder.Decode(&data)
	if err != nil {
		return data, err
	}

	return data, nil
}
