package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

// Block structure
type block struct {
	Transaction  string
	Nonce        int
	PreviousHash string
	CurrentHash  string
	Index        int
	Timestamp    string
}

// Blockchain is a slice of block pointers
var Blockchain []*block

// CalculateHash computes SHA-256 hash from block fields
func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return fmt.Sprintf("%x", hash)
}

// NewBlock creates and appends a new block to the chain
func NewBlock(transaction string, nonce int, previousHash string) *block {
	index := len(Blockchain)
	timestamp := time.Now().String()
	hashInput := transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp
	currentHash := CalculateHash(hashInput)

	b := &block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		CurrentHash:  currentHash,
		Index:        index,
		Timestamp:    timestamp,
	}

	Blockchain = append(Blockchain, b)
	return b
}

// ListBlocks prints all blocks in a formatted way
func ListBlocks() {
	fmt.Println("========== BLOCKCHAIN ==========")
	for _, b := range Blockchain {
		fmt.Printf("\n--- Block %d ---\n", b.Index)
		fmt.Printf("  Transaction  : %s\n", b.Transaction)
		fmt.Printf("  Nonce        : %d\n", b.Nonce)
		fmt.Printf("  Timestamp    : %s\n", b.Timestamp)
		fmt.Printf("  PreviousHash : %s\n", b.PreviousHash)
		fmt.Printf("  CurrentHash  : %s\n", b.CurrentHash)
	}
	fmt.Println("\n================================")
}

// ChangeBlock tampers with the transaction of a given block
func ChangeBlock(index int, newTransaction string) {
	if index < 0 || index >= len(Blockchain) {
		fmt.Println("Invalid block index.")
		return
	}
	Blockchain[index].Transaction = newTransaction
	fmt.Printf("Block %d transaction changed to: '%s'\n", index, newTransaction)
}

// VerifyChain checks if the blockchain has been tampered with
func VerifyChain() {
	fmt.Println("\n========== VERIFYING CHAIN ==========")
	valid := true

	for i, b := range Blockchain {
		// Recalculate hash from current (possibly tampered) fields
		hashInput := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + b.Timestamp
		recalculated := CalculateHash(hashInput)

		if recalculated != b.CurrentHash {
			fmt.Printf("\n❌ Block %d - TAMPERED!\n", i)
			fmt.Printf("   Transaction  : %s\n", b.Transaction)
			fmt.Printf("   Stored Hash  : %s\n", b.CurrentHash)
			fmt.Printf("   Actual Hash  : %s\n", recalculated)
			fmt.Printf("   >> Hash mismatch! The transaction was changed after the block was created.\n")
			valid = false
		} else {
			fmt.Printf("✅ Block %d - OK (Hash matches)\n", i)
		}

		// Check previous hash linkage (skip genesis)
		if i > 0 {
			if b.PreviousHash != Blockchain[i-1].CurrentHash {
				fmt.Printf("\n❌ Block %d - BROKEN LINK!\n", i)
				fmt.Printf("   Expected PreviousHash : %s\n", Blockchain[i-1].CurrentHash)
				fmt.Printf("   Stored  PreviousHash  : %s\n", b.PreviousHash)
				fmt.Printf("   >> This block no longer connects to Block %d correctly.\n", i-1)
				valid = false
			}
		}
	}

	fmt.Println()
	if valid {
		fmt.Println("✅ Blockchain is VALID. No tampering detected.")
	} else {
		fmt.Println("🚨 Blockchain is INVALID. Tampering detected!")
	}
	fmt.Println("=====================================")
}