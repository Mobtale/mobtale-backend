package models

// SessionLockKeyPrefix keys the advisory lock that makes one session's
// batches take turns, so its rate limit counts every event.
const SessionLockKeyPrefix = "events-session:"
