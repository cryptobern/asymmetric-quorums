package testdata

import (
	"encoding/json"
	"os"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Data is a collection of named test vectors.
type Data map[string]Vector

// Vector is a single test vector.
type Vector struct {
	B3              bool
	ToleratedSystem [][]int `json:"tolerated_system"`
	Universe        []int
}

func (vector *Vector) NativeUniverse() process.Set {
	out := make([]process.Process, len(vector.Universe))

	for idx, id := range vector.Universe {
		proc := process.TestProcess{ManualID: process.ID(id)}
		out[idx] = &proc
	}

	return *process.NewSet(out...)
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
