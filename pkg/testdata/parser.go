package testdata

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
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

func (vector *Vector) NativeFailproneSystem(lookup parser.ProcessIdentityMap) system.ExplicitAsymmetric {
	out := make(system.ExplicitAsymmetric)

	for processIDString, jsonSymmetricSystem := range vector.FailproneSystem {
		// Importantly, the top-level keys (identifying the processes whose symmetric failprone systems
		// are to follow) are string representation of the already-mapped-to-integer process pubkeys...
		processID, err := strconv.ParseInt(processIDString, 10, 64)
		if err != nil {
			panic(fmt.Sprintf("Invalid process ID on top level of failprone system of test vectors: %s", processIDString))
		}

		failproneSets := make([]explicit.Explicit, 0)
		for _, jsonFailproneSet := range jsonSymmetricSystem {
			processes := make([]process.Process, 0)

			for _, jsonProcess := range jsonFailproneSet {
				// The inner process keys are either already-mapped integers, or
				// string representations thereof in the JSON. In either case they're
				// strings due to our JSON parsing.
				jsonProcessID, err := strconv.ParseInt(jsonProcess.Identity, 10, 64)
				if err != nil {
					panic(fmt.Sprintf("Invalid process ID in inner level of failprone system of test vectors: %s", processIDString))
				}

				proc := process.TestProcess{ManualID: process.ID(jsonProcessID)}
				processes = append(processes, &proc)
			}

			failproneSets = append(failproneSets, explicit.New(processes...))
		}

		out[process.ID(processID)] = system.NewExplicitSymmetric(failproneSets...)
	}

	return out
}

func (vector *Vector) NativeToleratedSystem() set.Generic[process.Set] {
	out := set.NewGeneric[process.Set](set.GenericHasher[process.Process])

	for _, processes := range vector.ToleratedSystem {
		processSet := process.NewSetWithCapacity(len(processes))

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
