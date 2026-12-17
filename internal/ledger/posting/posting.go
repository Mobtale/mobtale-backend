package posting

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Entry moves Amount into (positive) or out of (negative) one account.
// Amounts are in the smallest currency unit (paise for INR).
type Entry struct {
	AccountID int64
	Amount    int64
}

var (
	ErrNoEntries  = errors.New("ledger: transaction has no entries")
	ErrUnbalanced = errors.New("ledger: entries do not sum to zero")
	ErrZeroAmount = errors.New("ledger: entry amount must not be zero")
	ErrMissingKey = errors.New("ledger: idempotency key is required")
)

// Validate checks the rules every transaction must meet before it touches the
// database: a non-empty idempotency key, at least one entry, no zero entries,
// and entries that sum to exactly zero.
func Validate(idempotencyKey string, entries []Entry) error {
	if strings.TrimSpace(idempotencyKey) == "" {
		return ErrMissingKey
	}
	if len(entries) == 0 {
		return ErrNoEntries
	}
	var sum int64
	for _, e := range entries {
		if e.Amount == 0 {
			return ErrZeroAmount
		}
		sum += e.Amount
	}
	if sum != 0 {
		return ErrUnbalanced
	}
	return nil
}

// AccountIDs returns the distinct account ids in ascending order. Locking
// accounts in this order prevents deadlocks between concurrent transactions.
func AccountIDs(entries []Entry) []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, e := range entries {
		if !seen[e.AccountID] {
			seen[e.AccountID] = true
			ids = append(ids, e.AccountID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// NetByAccount sums the entries per account.
func NetByAccount(entries []Entry) map[int64]int64 {
	net := map[int64]int64{}
	for _, e := range entries {
		net[e.AccountID] += e.Amount
	}
	return net
}

// Hash fingerprints a transaction's kind and entries, ignoring entry order, so
// an idempotency key reused with a different payload can be detected.
func Hash(kind string, entries []Entry) string {
	parts := make([]string, 0, len(entries))
	for _, e := range entries {
		parts = append(parts, strconv.FormatInt(e.AccountID, 10)+":"+strconv.FormatInt(e.Amount, 10))
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(kind + "|" + strings.Join(parts, ",")))
	return hex.EncodeToString(sum[:])
}
