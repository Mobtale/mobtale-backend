package handlers

import "context"

// UserFunc returns whose wallet a request reads, as earlier middleware found
// it from an SDK session or a partner secret and partnerUserRef. An empty id
// is a user the partner has never sent, whose wallet is empty. Routes supply
// it, so this module depends on neither session nor tenancy.
type UserFunc func(ctx context.Context) (partnerUserID string, ok bool)
