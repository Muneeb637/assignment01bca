package main

import (
	"assignment01bca_1659/assignment01bca"
	"fmt"
)

func main() {
	fmt.Println("=== Blockchain Assignment - Roll No: 1659 ===\n")

	// Genesis Block
	// Nonce = sum of digits of 1659 = 1+6+5+9 = 21
	genesisBlock := assignment01bca.NewBlock("Genesis Block - 1659", 21, "0")
	_ = genesisBlock

	// Block 1 - includes last 3 digits: 659
	assignment01bca.NewBlock("Alice sends 659 coins to Bob", 10, assignment01bca.Blockchain[0].CurrentHash)

	// Block 2
	assignment01bca.NewBlock("Bob sends 30 coins to Charlie", 15, assignment01bca.Blockchain[1].CurrentHash)

	// Block 3
	assignment01bca.NewBlock("Charlie sends 10 coins to Dave", 7, assignment01bca.Blockchain[2].CurrentHash)

	// Print the blockchain
	fmt.Println("\n--- Initial Blockchain ---")
	assignment01bca.ListBlocks()

	// Verify the chain (should be valid)
	fmt.Println("\n--- Verification Before Tampering ---")
	assignment01bca.VerifyChain()

	// Tamper with Block 1
	fmt.Println("\n--- Tampering with Block 1 ---")
	assignment01bca.ChangeBlock(1, "Alice sends 9999 coins to Hacker")

	// Verify the chain again (should detect tampering)
	fmt.Println("\n--- Verification After Tampering ---")
	assignment01bca.VerifyChain()
}