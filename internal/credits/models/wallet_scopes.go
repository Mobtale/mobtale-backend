package models

import "context"

// WalletScopes says which publisher and environment a user belongs to. The
// session module provides it.
type WalletScopes interface {
	WalletScope(ctx context.Context, partnerUserID string) (WalletScope, error)
}
