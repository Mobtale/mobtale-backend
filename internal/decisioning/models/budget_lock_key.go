package models

// BudgetLockKeyPrefix plus a campaign id names the transaction-scoped
// advisory lock taken while budget is held for, or spent on, that campaign.
// Verification takes the same lock before it spends, so a hold and a spend
// never race.
const BudgetLockKeyPrefix = "campaign-budget:"

// UserLockKeyPrefix plus a partner user id serialises one user's ad
// requests, so the rate limit, caps and open deliveries are read once.
const UserLockKeyPrefix = "decisioning-user:"
