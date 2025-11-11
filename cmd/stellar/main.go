// Package main provides the main application.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime/pprof"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

const systemFile = "pkg/testdata/stellar.json"

func analyze(sys system.ExplicitAsymmetric, idMap parser.ProcessIdentityMap) {
	allFailproneSets := set.NewGeneric[process.Set](process.SetHasher)

	totalFailproneSets := 0

	for proc, symSys := range sys {
		fullID := idMap.FromNumericalOrPanic(proc)
		fmt.Printf("%s\n", fullID.String())

		setCount := 0
		totalProcs := 0

		localUniverse := process.NewSet()

		sizes := make([]int, 0)
		it := symSys.FailproneSets.Iterator()
		for it.Next() {
			totalFailproneSets++
			setCount++

			failproneSet := it.Value().ProcessSet()
			allFailproneSets.Add(*failproneSet)

			localUniverse.InplaceUnion(failproneSet)
			size := failproneSet.Size()
			sizes = append(sizes, size)
			totalProcs += size
		}

		fmt.Printf("\tNumber of failprone sets: %d\n", setCount)
		fmt.Printf("\tNumber of unique processes in failprone sets: %d\n", localUniverse.Size())
		fmt.Printf("\tAverage number of processes per failprone set: %f\n", float64(totalProcs)/float64(setCount))
	}

	fmt.Println("")
	fmt.Printf("Total number of failprone sets across all processes: %d\n", totalFailproneSets)
	fmt.Printf("Total number of unique failprone sets across all processes: %d\n", allFailproneSets.Size())
}

func main() {
	profileFile, err := os.Create("benchmark.cpuprofile")
	if err != nil {
		log.Fatalf("Unable to create CPU profile file: %v", err)
	}
	pprof.StartCPUProfile(profileFile)
	defer pprof.StopCPUProfile()

	log.Printf("Loading Stellar failprone system from %s", systemFile)
	jsonSystem, err := parser.ParseAsymmetricSystem(systemFile)
	if err != nil {
		log.Fatalf("Error parsing system file: %v", err)
	}

	log.Println("Converting JSON system to native system")
	native, idMap := jsonSystem.ToNativeFailprone(nil)

	log.Println("Expanding native system to explicit system")

	expandedSystem := make(system.ExplicitAsymmetric)
	for id, symmetricSystem := range native {
		// log.Printf("\tExpanding system %d of size %d\n", id, symmetricSystem.FailproneSets.Size())
		expandedSystem[id] = symmetricSystem.ToExplicit()
	}

	analyze(expandedSystem, idMap)

	// Construct universe based on what we find
	universe := process.NewSet()
	for proc := range expandedSystem {
		universe.Add(&process.TestProcess{ManualID: proc})
	}

	log.Println("Checking B3 condition")
	b3, _ := b3checker.Check(*universe, expandedSystem)
	log.Printf("B3: %v", b3)

	log.Println("Constructing tolerated system")
	tolerated := guild.FindToleratedSystem(*universe, expandedSystem)
	_ = tolerated
	log.Println("Found tolerated system")
}
