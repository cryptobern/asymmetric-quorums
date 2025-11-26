package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
)

var CLI struct {
	Grid gridGeneratorCmd `cmd:"" name:"grid" help:"Generate a grid quorum."`
}

type gridGeneratorCmd struct {
	Attributes []string `arg:"" help:"Set of attributes. Each attribute should be of the form 'name=value1,value2,...', e.g. 'OS=Windows,Linux,Mac OS'."`
	Identities string   `optional:"" help:"File containing identities to use, one per line. Must contain at least as many identities as there are processes in the grid quorum. If left empty, synthetic identities will be used."`
}

func (grid *gridGeneratorCmd) Run() error {
	if len(grid.Attributes) != 2 {
		return fmt.Errorf("Currently only supporting exactly two attributes, got %d", len(grid.Attributes))
	}

	attributes, err := parseAttributes(grid.Attributes)
	if err != nil {
		return err
	}

	var identities []string
	if grid.Identities != "" {
		identities, err = readIdentitiesFromFile(grid.Identities)
		if err != nil {
			return err
		}
	}

	processes := generateProcesses(attributes, identities)
	log.Printf("Generated %d processes for grid quorum system", len(processes))

	attr1 := attributes[0].name
	attr2 := attributes[1].name

	belief1, err := createBeliefFor(attr1, processes)
	if err != nil {
		return err
	}
	belief2, err := createBeliefFor(attr2, processes)
	if err != nil {
		return err
	}

	believers := make([]believer, 0, len(processes))

	log.Printf("Assinging random beliefs to processes")
	for _, proc := range processes {
		coin := rand.Float64()
		if coin < 0.5 {
			believers = append(believers, believer{Belief: belief1, Identity: proc})
		} else {
			believers = append(believers, believer{Belief: belief2, Identity: proc})
		}
	}

	log.Printf("Serializing asymmetric quorum system to JSON")
	out, err := json.Marshal(believers)
	if err != nil {
		return err
	}

	fmt.Print(string(out))

	return nil
}
