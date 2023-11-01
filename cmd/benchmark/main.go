// Package main provides the library's main binary.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"time"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

const systemFile = "pkg/testdata/system-sb.json"

func main() {
	// Evaluate time it takes to B3-check the various systems in SB's system config.
	// Mirrors what is done by `src/plot_time_graph.py` in her repo.
	// timeB3CheckOfSBSystems()

	// This one serves to evaluate a sytem which takes a reasonable time to B3-check,
	// i.e. a few seconds, to take a look at e.g. its flame graph.
	evaluateOneSystem()
}

func evaluateOneSystem() {
	profileFile, err := os.Create("benchmark.cpuprofile")
	if err != nil {
		log.Fatalf("Unable to create CPU profile file: %v", err)
	}
	pprof.StartCPUProfile(profileFile)
	defer pprof.StopCPUProfile()

	// The system we care about
	systemID := "SBSymmetricExample20NodesAdapted3"

	log.Println("Reading system dictionary")
	systemDictionary, err := parser.ParseAsymmetricSystemDictionary(systemFile)
	if err != nil {
		log.Fatalf("Error parsing system file: %v", err)
	}

	jsonSystem, ok := systemDictionary.Systems[systemID]
	if !ok {
		log.Fatalf("Did not find system %s in system dictionary", systemID)
	}

	log.Println("Expanding system")
	native, _ := jsonSystem.ToNative(nil)
	expandedSystem := make(system.ExplicitAsymmetric)
	for id, symmetricSystem := range native {
		expandedSystem[id] = symmetricSystem.ToExplicit()
	}

	// Construct universe based on what we find
	universe := process.NewSet()
	for proc := range expandedSystem {
		universe.Add(&process.TestProcess{ManualID: proc})
	}

	log.Println("Evaluating B3 condition")
	b3Result := b3checker.Check(*universe, expandedSystem)

	log.Printf("B3: %v", b3Result)

	log.Println("Constructing tolerated system")
	_ = guild.FindToleratedSystem(*universe, expandedSystem)
}

func timeB3CheckOfSBSystems() {
	repeatB3 := 1

	durations := make(map[string]int64)

	log.Println("Parsing system dictionary JSON")
	now := time.Now()
	systemDictionary, err := parser.ParseAsymmetricSystemDictionary(systemFile)
	durations["parse_system_dict"] = time.Now().Sub(now).Microseconds()
	if err != nil {
		log.Fatalf("Error parsing system file: %v", err)
	}

	for systemID, jsonSystem := range systemDictionary.Systems {
		log.Printf("Timing system %s", systemID)

		log.Println("Converting to native")
		now = time.Now()
		native, _ := jsonSystem.ToNative(nil)
		durations[fmt.Sprintf("%s.to_native", systemID)] = time.Now().Sub(now).Microseconds()

		log.Println("Expanding to explicit system")
		now = time.Now()
		expandedSystem := make(system.ExplicitAsymmetric)
		for id, symmetricSystem := range native {
			expandedSystem[id] = symmetricSystem.ToExplicit()
		}
		durations[fmt.Sprintf("%s.expand", systemID)] = time.Now().Sub(now).Microseconds()

		log.Println("Checking B3")

		// Construct universe based on what we find
		universe := process.NewSet()
		for proc := range expandedSystem {
			universe.Add(&process.TestProcess{ManualID: proc})
		}

		now = time.Now()
		for i := 0; i < repeatB3; i++ {
			b3Result := b3checker.Check(*universe, expandedSystem)
			log.Printf("B3: %v", b3Result)
		}
		durations[fmt.Sprintf("%s.check_b3", systemID)] = time.Now().Sub(now).Microseconds() / int64(repeatB3)

		log.Println("Constructing tolerated system")

		now = time.Now()
		_ = guild.FindToleratedSystem(*universe, expandedSystem)
		durations[fmt.Sprintf("%s.tolerated_system", systemID)] = time.Now().Sub(now).Microseconds()
	}

	for key, time := range durations {
		fmt.Printf("%s,%v\n", key, time)
	}
}
