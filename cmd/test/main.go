// Package main provides the library's main binary.
package main

import (
	"log"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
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
	systemDict, err := parser.ParseAsymmetricSystemDictionary("pkg/testdata/senn.json")
	//jsonSystem, err := parser.ParseAsymmetricSystem("pkg/testdata/stellar.json")
	if err != nil {
		log.Fatalf("Error parsing dictionary: %v", err)
	}

	systems := []string{
		"network_partition",
		"network_partition_collapsed",
	}

	for _, systemID := range systems {
		jsonSystem, ok := systemDict.Systems[systemID]
		if !ok {
			log.Fatal("Did not find system in dict")
		}

		native, universe := prepareSystem(systemID, jsonSystem)

		b3Result, _ := b3checker.Check(*universe, native)
		if !b3Result {
			log.Fatalf("Error: B3 condition did not hold for system")
		}
		log.Println("\tB3 check succeeded")

		ts := guild.FindToleratedSystem(*universe, native)
		log.Printf("\tFound tolerated system: %+v", ts)
		log.Println()
	}
}

func prepareSystem(systemID string, jsonSystem parser.AsymmetricFailproneSystem) (system.ExplicitAsymmetric, *process.Set) {
	log.Printf("Handling system: %s", systemID)
	native, pidMap := jsonSystem.ToNative(nil)
	log.Println("\tProcess name mapping:")
	for _, identity := range pidMap.Identities() {
		log.Printf("\t\t %s => %d", identity.Identity, identity.ID())
	}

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
