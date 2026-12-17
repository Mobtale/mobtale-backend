// Package posting holds the pure rules for building balanced ledger entries.
// It has no database dependency, so it is fast to test and easy to review.
package posting

import (
	"errors"
	"fmt"
)

// FundCampaign moves a brand's payment into a campaign's budget.
func FundCampaign(brandCash, campaignBudget, amount int64) ([]Entry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("fund campaign: amount must be positive, got %d", amount)
	}
	return []Entry{
		{AccountID: brandCash, Amount: -amount},
		{AccountID: campaignBudget, Amount: amount},
	}, nil
}

// EngagementSplit is how one verified engagement's price is divided.
type EngagementSplit struct {
	PricePaise     int64 // what the brand pays per verified engagement (CPVE)
	UserCredits    int64 // reward value given to the user
	PublisherShare int64 // revenue share owed to the publisher
	MobtaleShare   int64 // what Mobtale keeps
}

// SplitEngagement divides a CPVE price: the user reward comes off the top, the
// publisher gets publisherBps (basis points, 3000 = 30%) of the remainder, and
// Mobtale keeps the rest. Integer maths only; any rounding remainder goes to
// Mobtale, so the parts always sum exactly to the price.
func SplitEngagement(pricePaise, userCredits int64, publisherBps int64) (EngagementSplit, error) {
	if pricePaise <= 0 {
		return EngagementSplit{}, errors.New("split: price must be positive")
	}
	if userCredits < 0 || userCredits > pricePaise {
		return EngagementSplit{}, errors.New("split: user credits must be between 0 and the price")
	}
	if publisherBps < 0 || publisherBps > 10000 {
		return EngagementSplit{}, errors.New("split: publisher share must be 0-10000 basis points")
	}
	net := pricePaise - userCredits
	pub := net * publisherBps / 10000
	return EngagementSplit{
		PricePaise:     pricePaise,
		UserCredits:    userCredits,
		PublisherShare: pub,
		MobtaleShare:   net - pub,
	}, nil
}

// EngagementAccounts are the accounts touched when an engagement is verified.
type EngagementAccounts struct {
	CampaignBudget   int64
	UserCredits      int64
	PublisherPayable int64
	MobtaleRevenue   int64
}

// VerifiedEngagement moves one engagement's price out of the campaign budget
// and into the user's credits, the publisher's payable and Mobtale's revenue.
// Zero parts are left out, because ledger entries may not be zero.
func VerifiedEngagement(acc EngagementAccounts, s EngagementSplit) ([]Entry, error) {
	if s.UserCredits+s.PublisherShare+s.MobtaleShare != s.PricePaise {
		return nil, errors.New("verified engagement: split does not add up to the price")
	}
	entries := []Entry{{AccountID: acc.CampaignBudget, Amount: -s.PricePaise}}
	if s.UserCredits > 0 {
		entries = append(entries, Entry{AccountID: acc.UserCredits, Amount: s.UserCredits})
	}
	if s.PublisherShare > 0 {
		entries = append(entries, Entry{AccountID: acc.PublisherPayable, Amount: s.PublisherShare})
	}
	if s.MobtaleShare > 0 {
		entries = append(entries, Entry{AccountID: acc.MobtaleRevenue, Amount: s.MobtaleShare})
	}
	return entries, nil
}

// RedeemCredits moves a user's credits to the publisher's redeemed-credits
// account when the publisher confirms the spend. Mobtale owes the publisher
// that amount at settlement.
func RedeemCredits(userCredits, redeemedCredits, amount int64) ([]Entry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("redeem: amount must be positive, got %d", amount)
	}
	return []Entry{
		{AccountID: userCredits, Amount: -amount},
		{AccountID: redeemedCredits, Amount: amount},
	}, nil
}

// Reverse returns the entries that exactly undo a previous transaction's
// entries. Post it with its own idempotency key (e.g. "reverse:<original>").
func Reverse(original []Entry) []Entry {
	out := make([]Entry, len(original))
	for i, e := range original {
		out[i] = Entry{AccountID: e.AccountID, Amount: -e.Amount}
	}
	return out
}
