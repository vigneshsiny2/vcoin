package hashchain

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"vcoins/ledger-service/domain"
)

// ComputeTransactionHash produces a deterministic SHA-256 hex digest for a
// ledger transaction. Inputs hashed:
//
//	ReferenceID | TransactionType | sorted(entry.AccountID:entry.Amount) | PreviousHash
//
// Entries are sorted by AccountID to guarantee a stable ordering regardless
// of the slice order the caller provides.
func ComputeTransactionHash(tx *domain.LedgerTransaction) string {
	// Sort entries by AccountID string for deterministic hashing.
	entries := make([]domain.LedgerEntry, len(tx.Entries))
	copy(entries, tx.Entries)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].AccountID.String() < entries[j].AccountID.String()
	})

	var sb strings.Builder
	sb.WriteString(tx.ReferenceID)
	sb.WriteString("|")
	sb.WriteString(string(tx.TransactionType))

	for _, e := range entries {
		sb.WriteString("|")
		sb.WriteString(e.AccountID.String())
		sb.WriteString(":")
		sb.WriteString(string(e.Direction))
		sb.WriteString(":")
		sb.WriteString(e.Amount.StringFixed(8))
	}

	sb.WriteString("|")
	if tx.PreviousHash != nil {
		sb.WriteString(*tx.PreviousHash)
	} else {
		sb.WriteString("GENESIS")
	}

	h := sha256.Sum256([]byte(sb.String()))
	return fmt.Sprintf("%x", h)
}

// VerifyChain walks an ordered slice of transactions and validates that each
// transaction's PreviousHash matches the preceding transaction's CurrentHash,
// and that every CurrentHash is correctly computed.
// Returns (true, -1) if the chain is intact.
// Returns (false, index) where index is the first broken link.
func VerifyChain(transactions []domain.LedgerTransaction) (bool, int) {
	for i, tx := range transactions {
		// 1. Verify the current hash is correctly computed.
		expected := ComputeTransactionHash(&tx)
		if tx.CurrentHash != expected {
			return false, i
		}

		// 2. Verify the chain link: PreviousHash must match the preceding record's CurrentHash.
		if i == 0 {
			// Genesis transaction: PreviousHash must be nil.
			if tx.PreviousHash != nil {
				return false, i
			}
			continue
		}

		prev := transactions[i-1]
		if tx.PreviousHash == nil || *tx.PreviousHash != prev.CurrentHash {
			return false, i
		}
	}
	return true, -1
}
