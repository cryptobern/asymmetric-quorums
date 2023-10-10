package testdata

import (
	"encoding/json"
	"os"
)

// Data is a collection of named test vectors.
type Data map[string]Vector

// Vector is a single test vector.
type Vector struct {
	B3              bool
	ToleratedSystem [][]int `json:"tolerated_system"`
	Universe        []int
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
