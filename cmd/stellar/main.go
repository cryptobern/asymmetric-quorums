// Package main provides the main application.
package main

import (
	"fmt"
	"log"
	"math/rand"
	// "os"
	// "runtime/pprof"
	"time"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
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
			allFailproneSets.Add(failproneSet)

			localUniverse.InplaceUnion(&failproneSet)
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
	log.Printf("Loading Stellar failprone system from %s", systemFile)
	jsonSystem, err := parser.ParseAsymmetricSystem(systemFile)
	if err != nil {
		log.Fatalf("Error parsing system file: %v", err)
	}

	log.Println("Converting JSON system to native quorum system")
	native, idMap := jsonSystem.ToNativeQuorum(nil)
	_ = idMap

	benchmarkGuildChecker(native)

	// // Construct universe based on what we find
	// universe := process.NewSet()
	// for proc := range expandedSystem {
	// 	universe.Add(&process.TestProcess{ManualID: proc})
	// }
	//
	// log.Println("Checking B3 condition")
	// b3, _ := b3checker.Check(*universe, expandedSystem)
	// log.Printf("B3: %v", b3)
	//
	// log.Println("Constructing tolerated system")
	// tolerated := guild.FindToleratedSystem(*universe, expandedSystem)
	// _ = tolerated
	// log.Println("Found tolerated system")
}

func benchmarkGuildChecker(system quorum.AsymmetricSystem) {
	// How often to repeat the construction for each guild candidate
	count := 1000

	// How many guild candidates to check
	repetitions := 10

	// How many candidates permitted for a guild (just for curiosity)
	hadGuild := 0

	universe := process.NewSet()
	for proc := range system {
		universe.Add(&process.TestProcess{ManualID: proc})
	}
	processList := universe.Items()

	timings := make([]int64, 0, repetitions)

	// Get subset of universe of cardinality roughly 2/3 to check with
	cardinality := universe.Size() * 2 / 3
	candidateSet := process.NewSet()
	candidateSet = universe.Clone()

	for _ = range repetitions {
		// profileFile, err := os.Create("benchmark.cpuprofile")
		// if err != nil {
		// 	log.Fatalf("Unable to create CPU profile file: %v", err)
		// }
		// pprof.StartCPUProfile(profileFile)
		// defer pprof.StopCPUProfile()

		candidateSet.Wipe()
		for candidateSet.Size() < cardinality {
			// Very inefficient as we will sample processes already part of the
			// candidate set, but good enough for a benchmark.
			i := rand.Intn(len(processList))
			candidateSet.Add(processList[i])
		}

		// fmt.Printf("Got candidate guild with %d entries: %s\n", candidateSet.Size(), candidateSet)

		start := time.Now()
		for _ = range count - 1 {
			// This is just to measure timings
			guild.ContainsGuild(system, *candidateSet)
		}
		ok, _ := guild.ContainsGuild(system, *candidateSet)
		end := time.Now()

		elapsed := end.Sub(start)
		timePerCall := elapsed.Microseconds() / int64(count)
		timings = append(timings, timePerCall)

		if ok {
			hadGuild++
		}
	}

	sum := int64(0)
	for _, x := range timings {
		sum += x
	}
	avg := float64(sum) / float64(len(timings))
	fmt.Printf("%f us on average\n", avg)
	fmt.Printf("%d / %d had a guild\n", hadGuild, repetitions)
}
