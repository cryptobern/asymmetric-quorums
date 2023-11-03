// Package main provides the library's main binary.
package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"runtime/pprof"
	"time"
	"unsafe"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Trie foo
type Trie struct {
	root      *Node
	nodeCount int
}

// Insert foo
func (t *Trie) Insert(item uint64) {
	cur := t.root

	for i := 63; i >= 0; i-- {
		//for i := 0; i < 64; i++ {
		cur.visited++

		mask := uint64(0x01) << i
		bit := item & mask

		if bit == 0 {
			if cur.zero == nil {
				cur.zero = &Node{}
				t.nodeCount++
			}
			cur = cur.zero
		} else {
			if cur.one == nil {
				cur.one = &Node{}
				t.nodeCount++
			}

			cur = cur.one
		}
	}
}

// Walk foo
func Walk(t *Trie, callback func(n *Node, depth int)) {
	walk(t.root, 0, callback)
}

func walk(n *Node, depth int, callback func(n *Node, depth int)) {
	callback(n, depth)

	if n.one != nil {
		walk(n.one, depth+1, callback)
	}

	if n.zero != nil {
		walk(n.zero, depth+1, callback)
	}
}

// Node bar
type Node struct {
	zero    *Node
	one     *Node
	visited int
}

func main() {
	systemDict, err := parser.ParseAsymmetricSystemDictionary("pkg/testdata/symmetric.json")
	//jsonSystem, err := parser.ParseAsymmetricSystem("pkg/testdata/stellar.json")
	if err != nil {
		log.Fatalf("Error parsing dictionary: %v", err)
	}

	systems := []string{
		//"SYMMETRIC_10",
		//"SYMMETRIC_11",
		//"SYMMETRIC_12",
		//"SYMMETRIC_13",
		//"SYMMETRIC_14",
		//"SYMMETRIC_15",
		//"SYMMETRIC_16",
		//"SYMMETRIC_17",
		//"SYMMETRIC_18",
		//"SYMMETRIC_19",
		"SYMMETRIC_20",
	}

	for _, systemID := range systems {
		jsonSystem, ok := systemDict.Systems[systemID]
		if !ok {
			log.Fatal("Did not find system in dict")
		}

		log.Printf("Analyzing system: %s", systemID)
		analyze(jsonSystem)
		log.Println()
	}

	f, err := os.Create("tree.memprofile")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer f.Close()
	//runtime.GC()
	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal("could not write memory profile: ", err)
	}

	fmt.Println("Hit enter to exit")
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
}

func analyze(jsonSystem parser.AsymmetricFailproneSystem) {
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

	t := Trie{}
	t.root = &Node{}

	procCount := 0
	mapCount := 0
	log.Println("Inserting elements into bitmap")
	now := time.Now()
	for _, symSystem := range expandedSystem {
		procCount++
		for _, explicit := range symSystem.FailproneSets.Items() {
			uints := explicit.ProcessSet().Inner().Bitmaps()

			if len(uints) != 1 {
				log.Fatalf("Got bitmap set with more than one uint64")
			}

			mapCount++
			t.Insert(uints[0])
		}
	}
	dur := time.Now().Sub(now).Seconds()
	log.Printf("Took %f seconds to add %d items across %d processes", dur, mapCount, procCount)

	nodeSize := int(unsafe.Sizeof(Node{}))

	nodeCountBound := mapCount * 64
	nodeMemBound := nodeCountBound * nodeSize
	log.Printf("Memory usage upper bound: At most %d nodes (@%d B each) = %d", nodeCountBound, nodeSize, nodeMemBound)

	nodeCountActual := t.nodeCount
	nodeMemActual := nodeCountActual * nodeSize
	log.Printf("Actual memory usage: %d nodes (@%d B each) = %d", nodeCountActual, nodeSize, nodeMemActual)

	compression := int(math.Round(100 * float64(nodeMemActual) / float64(nodeMemBound)))
	log.Printf("Ratio: %d%%", compression)

	visits := make(map[int][]int)
	fill := make(map[int][]int)

	callback := func(n *Node, depth int) {
		visits[depth] = append(visits[depth], n.visited)

		usage := 0
		if n.one != nil {
			usage++
		}
		if n.zero != nil {
			usage++
		}
		fill[depth] = append(fill[depth], usage)
	}
	Walk(&t, callback)

	visitsAvg := make(map[int]float64)
	fillAvg := make(map[int]float64)

	for depth, values := range visits {
		sum := 0
		for _, x := range values {
			sum += x
		}

		visitsAvg[depth] = float64(sum) / float64(len(values))
	}

	for depth, values := range fill {
		sum := 0
		for _, x := range values {
			sum += x
		}

		fillAvg[depth] = float64(sum) / float64(len(values))
	}

	for depth := 0; depth <= 64; depth++ {
		log.Printf("Depth %d: Avg visits = %f, Avg Fill = %f", depth, visitsAvg[depth], fillAvg[depth])
	}
}
