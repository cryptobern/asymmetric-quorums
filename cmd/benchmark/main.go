// Package main provides the library's main binary.
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

const systemFile = "pkg/testdata/symmetric.json"

// Limit to only processing these systems
var systems = []string{
	"SYMMETRIC_10",
	"SYMMETRIC_11",
	"SYMMETRIC_12",
	"SYMMETRIC_13",
	"SYMMETRIC_14",
	"SYMMETRIC_15",
	"SYMMETRIC_16",
	"SYMMETRIC_17",
	"SYMMETRIC_18",
	"SYMMETRIC_19",
	"SYMMETRIC_20",
	// "SYMMETRIC_21",
	// "SYMMETRIC_22",
}

// How many times to repeat B3 measurements
const repeatB3 = 10

const repeatToleratedSystem = 10

type systemDictionary map[string]system.ExplicitAsymmetric

func main() {
	jsonSystemDict := parseSystemDictionary()

	fmt.Println("system,operation,duration_microseconds")
	for _, systemID := range systems {
		jsonSystem, ok := jsonSystemDict.Systems[systemID]
		if !ok {
			log.Fatalf("System %s not found in system dictionary", systemID)
		}

		if !slices.Contains(systems, systemID) {
			continue
		}

		native, universe := prepareSystem(systemID, jsonSystem)

		//b3Times := timeB3(native, *universe)
		//for _, time := range b3Times {
		//	fmt.Printf("%s,b3,%d\n", systemID, time)
		//}

		toleratedTimes := timeToleratedSystem(native, *universe)
		for _, time := range toleratedTimes {
			fmt.Printf("%s,tolerated_system,%d\n", systemID, time)
		}
	}
}

func timeB3(native system.ExplicitAsymmetric, universe process.Set) []int64 {
	log.Printf("\tTiming B3")

	durations := make([]int64, 0)

	for i := 0; i < repeatB3; i++ {
		now := time.Now()
		b3Result, _ := b3checker.Check(universe, native)
		if !b3Result {
			log.Fatal("Error: B3 condition did not hold for system")
		}
		delta := time.Now().Sub(now).Microseconds() / int64(repeatB3)
		durations = append(durations, delta)
	}

	return durations
}

func timeToleratedSystem(native system.ExplicitAsymmetric, universe process.Set) []int64 {
	log.Println("\tTiming Tolerated System Generation")

	durations := make([]int64, 0)

	for i := 0; i < repeatToleratedSystem; i++ {
		now := time.Now()
		_ = guild.FindToleratedSystem(universe, native)
		delta := time.Now().Sub(now).Microseconds() / int64(repeatToleratedSystem)

		durations = append(durations, delta)
	}

	return durations
}

func parseSystemDictionary() parser.AsymmetricFailproneSystemDictionary {
	log.Println("Parsing system dictionary JSON")
	systemDictionary, err := parser.ParseAsymmetricSystemDictionary(systemFile)
	if err != nil {
		log.Fatalf("Error parsing system file: %v", err)
	}

	return systemDictionary
}

func prepareSystem(systemID string, jsonSystem parser.AsymmetricSystem) (system.ExplicitAsymmetric, *process.Set) {
	log.Printf("Handling system: %s", systemID)
	log.Println("\tConverting to native")
	native, _ := jsonSystem.ToNativeFailprone(nil)

	log.Println("\tExpanding to explicit system")
	expandedSystem := make(system.ExplicitAsymmetric)
	for id, symmetricSystem := range native {
		expandedSystem[id] = symmetricSystem.ToExplicit()
	}

	log.Println("\tConstructing universe")
	// Construct universe based on what we find
	universe := process.NewSet()
	for proc := range expandedSystem {
		universe.Add(&process.TestProcess{ManualID: proc})
	}

	return expandedSystem, universe
}

// 	log.Println("Constructing tolerated system")

// 	now = time.Now()
// 	_ = guild.FindToleratedSystem(*universe, expandedSystem)
// 	durations[fmt.Sprintf("%s.tolerated_system", systemID)] = time.Now().Sub(now).Microseconds()
// }
