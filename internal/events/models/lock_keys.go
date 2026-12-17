package models

// SessionLockKeyPrefix keys the advisory lock that makes one session's
// batches take turns, so its rate limit counts every event.
const SessionLockKeyPrefix = "events-session:"

// RollupLockKey keeps two workers from rebuilding summaries at once.
const RollupLockKey = "events-rollup"
