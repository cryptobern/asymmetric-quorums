package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/cmd/generator/grid"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/cmd/generator/threshold"
)

type Globals struct {
	Identities string `optional:"" help:"File containing identities to use, one per line. Must contain at least as many identities as there are processes in the grid quorum. If left empty, synthetic identities will be used."`
}

type CLI struct {
	Globals
	Grid      gridGeneratorCmd      `cmd:"" name:"grid" help:"Generate a grid quorum."`
	Threshold thresholdGeneratorCmd `cmd:"" name:"threshold" help:"Generate a 2/3 majority threshold quorum system"`
}

type thresholdGeneratorCmd struct {
	Count int `arg:"" help:"Number of processes to include"`
}

func (cmd *thresholdGeneratorCmd) Run(globals Globals) error {
	identities, err := getIdentitiesOrEmpty(globals.Identities)
	fmt.Printf("Got IDs %v\n", identities)
	if err != nil {
		return err
	}

	if identities != nil && len(identities) < cmd.Count {
		return fmt.Errorf("Insufficient identities (%d) for requested count of processes (%d)", len(identities), cmd.Count)
	}

	system := threshold.TwoThirdsMajority(cmd.Count, identities)
	log.Printf("Generated 2/3-threshold majority system for %d processes", len(system))

	log.Printf("Serializing asymmetric quorum system to JSON")
	out, err := json.Marshal(system)
	if err != nil {
		return err
	}

	fmt.Print(string(out))

	return nil
}

type gridGeneratorCmd struct {
	Attributes []string `arg:"" help:"Set of attributes. Each attribute should be of the form 'name=value1,value2,...', e.g. 'OS=Windows,Linux,Mac OS'."`
}

func (cmd *gridGeneratorCmd) Run(globals Globals) error {
	if len(cmd.Attributes) != 2 {
		return fmt.Errorf("Currently only supporting exactly two attributes, got %d", len(cmd.Attributes))
	}

	attributes, err := parseAttributes(cmd.Attributes)
	if err != nil {
		return err
	}

	identities, err := getIdentitiesOrEmpty(globals.Identities)
	if err != nil {
		return err
	}

	processes := grid.GenerateProcesses(attributes, identities)
	log.Printf("Generated %d processes for grid quorum system", len(processes))

	attr1 := attributes[0].Name
	attr2 := attributes[1].Name

	belief1, err := grid.CreateBeliefFor(attr1, processes)
	if err != nil {
		return err
	}
	belief2, err := grid.CreateBeliefFor(attr2, processes)
	if err != nil {
		return err
	}

	believers := make([]grid.Believer, 0, len(processes))

	log.Printf("Assinging random beliefs to processes")
	for _, proc := range processes {
		coin := rand.Float64()
		if coin < 0.5 {
			believers = append(believers, grid.Believer{Belief: belief1, Identity: proc})
		} else {
			believers = append(believers, grid.Believer{Belief: belief2, Identity: proc})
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

func getIdentitiesOrEmpty(identitiesFile string) ([]string, error) {
	if identitiesFile == "" {
		return []string{}, nil
	}

	identities, err := readIdentitiesFromFile(identitiesFile)
	fmt.Printf("Got IDs %v\n", identities)
	return identities, err
}
